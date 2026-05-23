package cacheSync

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"git.168tzi.com/cash/common/fanout"
	"git.168tzi.com/cash/common/trace"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/dao/cache"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/syncx"
	"gorm.io/gorm"
)

const (
	sfMenuItem     = "tgbotMenuItem-%d"
	sfMenuChildren = "tgbotMenuChildren-c%d-a%d-p%d"
	sfMenuAll      = "tgbotMenuAll-c%d-a%d"
	sfBotToken     = "tgbotBotToken-%s"
)

// AsyncMetrics 异步操作指标
type AsyncMetrics struct {
	QueueFullCount int64
	SuccessCount   int64
	FailCount      int64
}

// MenuCacheSync 菜单缓存同步层（singleflight + 异步写 + 失效）
type MenuCacheSync struct {
	MenuCache       cache.MenuCache
	BotTokenCache   cache.BotTokenCache
	MenusDao        db.TgBotMenusDao
	MenuContentsDao db.TgBotMenuContentsDao
	BotTokensDao    db.TgBotTokensDao
	conf            *config.Config
	async           *fanout.Fanout
	sf              syncx.SingleFlight
	metrics         *AsyncMetrics
}

// NewMenuCacheSync 构造 MenuCacheSync
func NewMenuCacheSync(c *config.Config, rdCli *redis.Redis, conn *gorm.DB) *MenuCacheSync {
	return &MenuCacheSync{
		MenuCache:       cache.NewMenuOpr(rdCli, c.CacheExpire, base.CacheExpireJitter),
		BotTokenCache:   cache.NewBotTokenOpr(rdCli, c.CacheExpire, base.CacheExpireJitter),
		MenusDao:        db.NewTgBotMenusOpr(*conn),
		MenuContentsDao: db.NewTgBotMenuContentsOpr(*conn),
		BotTokensDao:    db.NewTgBotTokensOpr(*conn),
		conf:            c,
		async:           fanout.New("tgbot-menu-cache", fanout.Worker(20), fanout.Buffer(2048)),
		sf:              syncx.NewSingleFlight(),
		metrics:         &AsyncMetrics{},
	}
}

// recordFailCount 记录失败次数，每 20 次告警
func (p *MenuCacheSync) recordFailCount(operation string, err error) {
	newCount := atomic.AddInt64(&p.metrics.FailCount, 1)
	if newCount%20 == 0 {
		logx.Errorf("[MenuCacheSync ALERT] %s failed %d times, latest err: %v", operation, newCount, err)
	}
}

// recordQueueFullCount 记录 fanout 队列满次数，每 20 次告警
func (p *MenuCacheSync) recordQueueFullCount(operation string) {
	newCount := atomic.AddInt64(&p.metrics.QueueFullCount, 1)
	if newCount%20 == 0 {
		logx.Errorf("[MenuCacheSync ALERT] %s queue full %d times, consider increasing buffer/worker", operation, newCount)
	}
}

// ============================ 异步写 / 删除 ============================

// asyncSetItem 异步写单菜单 item，关键操作：队列满时降级同步
func (p *MenuCacheSync) asyncSetItem(ctx context.Context, menuId int64, item *cache.MenuItem) {
	if err := p.async.Do(ctx, func(asyncCtx context.Context) {
		timeoutCtx, cancel := trace.NewContextWithTraceAndTimeout(asyncCtx, 2*time.Second)
		defer cancel()
		if err := p.MenuCache.SetMenuItem(timeoutCtx, menuId, item); err != nil {
			p.recordFailCount("asyncSetItem", err)
			logx.WithContext(timeoutCtx).Errorf("MenuCacheSync asyncSetItem err menuId(%d) err(%+v)", menuId, err)
			return
		}
		atomic.AddInt64(&p.metrics.SuccessCount, 1)
	}); err != nil {
		p.recordQueueFullCount("asyncSetItem")
		syncCtx, cancel := trace.NewContextWithTraceAndTimeout(ctx, 2*time.Second)
		defer cancel()
		if syncErr := p.MenuCache.SetMenuItem(syncCtx, menuId, item); syncErr != nil {
			logx.WithContext(syncCtx).Errorf("MenuCacheSync asyncSetItem fallback sync err menuId(%d) err(%+v)", menuId, syncErr)
		}
	}
}

// asyncSetChildrenIndex 非关键操作：队列满时跳过
func (p *MenuCacheSync) asyncSetChildrenIndex(ctx context.Context, companyId, agentId, parentId int64, ids []int64) {
	if err := p.async.Do(ctx, func(asyncCtx context.Context) {
		timeoutCtx, cancel := trace.NewContextWithTraceAndTimeout(asyncCtx, 2*time.Second)
		defer cancel()
		if err := p.MenuCache.SetChildrenIndex(timeoutCtx, companyId, agentId, parentId, ids); err != nil {
			p.recordFailCount("asyncSetChildrenIndex", err)
			logx.WithContext(timeoutCtx).Errorf("MenuCacheSync asyncSetChildrenIndex err company(%d) agent(%d) parent(%d) err(%+v)",
				companyId, agentId, parentId, err)
			return
		}
		atomic.AddInt64(&p.metrics.SuccessCount, 1)
	}); err != nil {
		p.recordQueueFullCount("asyncSetChildrenIndex")
		logx.WithContext(ctx).Infof("MenuCacheSync asyncSetChildrenIndex queue full, skip company(%d) agent(%d) parent(%d)",
			companyId, agentId, parentId)
	}
}

// asyncSetAllIndex 非关键操作：队列满时跳过
func (p *MenuCacheSync) asyncSetAllIndex(ctx context.Context, companyId, agentId int64, ids []int64) {
	if err := p.async.Do(ctx, func(asyncCtx context.Context) {
		timeoutCtx, cancel := trace.NewContextWithTraceAndTimeout(asyncCtx, 2*time.Second)
		defer cancel()
		if err := p.MenuCache.SetAllIndex(timeoutCtx, companyId, agentId, ids); err != nil {
			p.recordFailCount("asyncSetAllIndex", err)
			logx.WithContext(timeoutCtx).Errorf("MenuCacheSync asyncSetAllIndex err company(%d) agent(%d) err(%+v)",
				companyId, agentId, err)
			return
		}
		atomic.AddInt64(&p.metrics.SuccessCount, 1)
	}); err != nil {
		p.recordQueueFullCount("asyncSetAllIndex")
		logx.WithContext(ctx).Infof("MenuCacheSync asyncSetAllIndex queue full, skip company(%d) agent(%d)",
			companyId, agentId)
	}
}

// asyncDelete 通用异步删除（关键操作：队列满时降级同步）
func (p *MenuCacheSync) asyncDelete(ctx context.Context, opName string, fn func(c context.Context) error) {
	if err := p.async.Do(ctx, func(asyncCtx context.Context) {
		timeoutCtx, cancel := trace.NewContextWithTraceAndTimeout(asyncCtx, 2*time.Second)
		defer cancel()
		if err := fn(timeoutCtx); err != nil {
			p.recordFailCount(opName, err)
			logx.WithContext(timeoutCtx).Errorf("MenuCacheSync %s async err: %+v", opName, err)
			return
		}
		atomic.AddInt64(&p.metrics.SuccessCount, 1)
	}); err != nil {
		p.recordQueueFullCount(opName)
		syncCtx, cancel := trace.NewContextWithTraceAndTimeout(ctx, 2*time.Second)
		defer cancel()
		if syncErr := fn(syncCtx); syncErr != nil {
			logx.WithContext(syncCtx).Errorf("MenuCacheSync %s fallback sync err: %+v", opName, syncErr)
		}
	}
}

// ============================ 回源 ============================

// loadAndCacheItemFromDB 从 DB 加载菜单 + 内容并异步缓存
// 返回 nil 表示菜单不存在（已写哨兵）
func (p *MenuCacheSync) loadAndCacheItemFromDB(ctx context.Context, menuId int64) (*cache.MenuItem, error) {
	dbCtx, cancel := trace.NewContextWithTraceAndTimeout(ctx, 2*time.Second)
	defer cancel()

	menu, err := p.MenusDao.FindOne(dbCtx, menuId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不存在：写哨兵防穿透
			p.asyncSetItem(ctx, menuId, nil)
			return nil, nil
		}
		return nil, err
	}

	content, err := p.MenuContentsDao.FindByMenuID(dbCtx, menuId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		// content 查询出错，不写缓存，但仍返回菜单
		logx.WithContext(dbCtx).Errorf("loadAndCacheItemFromDB FindByMenuID err menuId(%d) err(%+v)", menuId, err)
		return &cache.MenuItem{Menu: menu}, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		content = nil
	}

	item := &cache.MenuItem{Menu: menu, Content: content}
	p.asyncSetItem(ctx, menuId, item)
	return item, nil
}

// loadAndCacheChildrenIndexFromDB 从 DB 加载某父级下所有子菜单 ID（含 enabled/disabled）
func (p *MenuCacheSync) loadAndCacheChildrenIndexFromDB(ctx context.Context, companyId, agentId, parentId int64) ([]int64, error) {
	dbCtx, cancel := trace.NewContextWithTraceAndTimeout(ctx, 3*time.Second)
	defer cancel()

	menus, err := p.MenusDao.FindByCompanyIDAndParentIdAndAgentId(dbCtx, companyId, parentId, agentId)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0)
	if menus != nil {
		ids = make([]int64, 0, len(*menus))
		for _, m := range *menus {
			ids = append(ids, m.ID)
		}
	}
	p.asyncSetChildrenIndex(ctx, companyId, agentId, parentId, ids)
	return ids, nil
}

// loadAndCacheAllIndexFromDB 从 DB 加载某 (company, agent) 下所有菜单 ID
func (p *MenuCacheSync) loadAndCacheAllIndexFromDB(ctx context.Context, companyId, agentId int64) ([]int64, error) {
	dbCtx, cancel := trace.NewContextWithTraceAndTimeout(ctx, 3*time.Second)
	defer cancel()

	menus, err := p.MenusDao.FindByCompanyIdAndAgentId(dbCtx, companyId, agentId)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0)
	if menus != nil {
		ids = make([]int64, 0, len(*menus))
		for _, m := range *menus {
			ids = append(ids, m.ID)
		}
	}
	p.asyncSetAllIndex(ctx, companyId, agentId, ids)
	return ids, nil
}

// fetchMenuItems 批量取菜单 items，对未命中走 singleflight 回源
// 返回 menuId -> *MenuItem 映射（哨兵值会以 nil 返回）
func (p *MenuCacheSync) fetchMenuItems(ctx context.Context, ids []int64) (map[int64]*cache.MenuItem, error) {
	if len(ids) == 0 {
		return map[int64]*cache.MenuItem{}, nil
	}
	hits, misses, err := p.MenuCache.MGetMenuItems(ctx, ids)
	if err != nil {
		// 缓存读取失败，全部回源
		logx.WithContext(ctx).Errorf("fetchMenuItems MGet err(%+v) ids(%v)", err, ids)
		hits = make(map[int64]*cache.MenuItem, len(ids))
		misses = ids
	}

	for _, id := range misses {
		mid := id
		item, sfErr := p.singleflightLoadItem(ctx, mid)
		if sfErr != nil {
			logx.WithContext(ctx).Errorf("fetchMenuItems load missed err menuId(%d) err(%+v)", mid, sfErr)
			continue
		}
		hits[mid] = item
	}
	return hits, nil
}

// singleflightLoadItem singleflight + 回源
func (p *MenuCacheSync) singleflightLoadItem(ctx context.Context, menuId int64) (*cache.MenuItem, error) {
	res, err := p.sf.Do(fmt.Sprintf(sfMenuItem, menuId), func() (interface{}, error) {
		// 双重检查：可能在排队期间已被别的请求填回缓存
		if cached, hit, cErr := p.MenuCache.GetMenuItem(ctx, menuId); cErr == nil && hit {
			return cached, nil
		}
		return p.loadAndCacheItemFromDB(ctx, menuId)
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	item, ok := res.(*cache.MenuItem)
	if !ok {
		return nil, nil
	}
	return item, nil
}

// ============================ 对外读接口 ============================

// GetMenuItem 取单菜单+内容；不存在时返回 (nil, nil)
func (p *MenuCacheSync) GetMenuItem(ctx context.Context, menuId int64) (*cache.MenuItem, error) {
	if menuId <= 0 {
		return nil, nil
	}
	item, hit, err := p.MenuCache.GetMenuItem(ctx, menuId)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetMenuItem cache err menuId(%d) err(%+v)", menuId, err)
		// 缓存出错时仍尝试回源
	} else if hit {
		return item, nil
	}
	return p.singleflightLoadItem(ctx, menuId)
}

// GetMainMenusBundle 拉取主菜单（parentId=0）列表 + 各菜单 content
// 返回 menus（按 sort 排序，含 enabled/disabled，由消费侧决定是否过滤）+ contents map（key=menuId，nil 表示无 content）
func (p *MenuCacheSync) GetMainMenusBundle(ctx context.Context, companyId, agentId int64) ([]model.TgBotMenu, map[int64]*model.TgBotMenuContent, error) {
	return p.GetSubMenusBundle(ctx, companyId, agentId, 0)
}

// GetSubMenusBundle 拉取指定父菜单下的子菜单列表 + 各菜单 content
func (p *MenuCacheSync) GetSubMenusBundle(ctx context.Context, companyId, agentId, parentId int64) ([]model.TgBotMenu, map[int64]*model.TgBotMenuContent, error) {
	ids, hit, err := p.MenuCache.GetChildrenIndex(ctx, companyId, agentId, parentId)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetSubMenusBundle children index cache err company(%d) agent(%d) parent(%d) err(%+v)",
			companyId, agentId, parentId, err)
	}
	if !hit {
		res, sfErr := p.sf.Do(fmt.Sprintf(sfMenuChildren, companyId, agentId, parentId), func() (interface{}, error) {
			// 双重检查
			if cached, h, cErr := p.MenuCache.GetChildrenIndex(ctx, companyId, agentId, parentId); cErr == nil && h {
				return cached, nil
			}
			return p.loadAndCacheChildrenIndexFromDB(ctx, companyId, agentId, parentId)
		})
		if sfErr != nil {
			return nil, nil, sfErr
		}
		ids, _ = res.([]int64)
	}

	return p.assembleBundle(ctx, ids)
}

// GetAllMenusBundle 拉取 (company, agent) 下所有菜单 + content
func (p *MenuCacheSync) GetAllMenusBundle(ctx context.Context, companyId, agentId int64) ([]model.TgBotMenu, map[int64]*model.TgBotMenuContent, error) {
	ids, hit, err := p.MenuCache.GetAllIndex(ctx, companyId, agentId)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetAllMenusBundle all index cache err company(%d) agent(%d) err(%+v)",
			companyId, agentId, err)
	}
	if !hit {
		res, sfErr := p.sf.Do(fmt.Sprintf(sfMenuAll, companyId, agentId), func() (interface{}, error) {
			if cached, h, cErr := p.MenuCache.GetAllIndex(ctx, companyId, agentId); cErr == nil && h {
				return cached, nil
			}
			return p.loadAndCacheAllIndexFromDB(ctx, companyId, agentId)
		})
		if sfErr != nil {
			return nil, nil, sfErr
		}
		ids, _ = res.([]int64)
	}

	return p.assembleBundle(ctx, ids)
}

// assembleBundle 根据 ID 列表批量取 items 并组装 menus + contents
func (p *MenuCacheSync) assembleBundle(ctx context.Context, ids []int64) ([]model.TgBotMenu, map[int64]*model.TgBotMenuContent, error) {
	if len(ids) == 0 {
		return []model.TgBotMenu{}, map[int64]*model.TgBotMenuContent{}, nil
	}
	itemsMap, err := p.fetchMenuItems(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	menus := make([]model.TgBotMenu, 0, len(ids))
	contents := make(map[int64]*model.TgBotMenuContent, len(ids))
	for _, id := range ids {
		item, ok := itemsMap[id]
		if !ok || item == nil || item.Menu == nil {
			continue
		}
		menus = append(menus, *item.Menu)
		if item.Content != nil {
			contents[id] = item.Content
		}
	}
	return menus, contents, nil
}

// ============================ 失效接口 ============================

// InvalidateAfterAddOrUpdate 在新增 / 更新菜单后清理相关缓存
// menuId: 必填; companyId/agentId: 必填; newParentID: 当前 parent; oldParentID: 仅在 update 时填写（无变化或新增可传 -1）
// isAdd: 新增标志，新增时还会清理 all 索引
func (p *MenuCacheSync) InvalidateAfterAddOrUpdate(ctx context.Context, menuId, companyId, agentId, newParentID, oldParentID int64, isAdd bool) {
	// 1) 单菜单 item
	mid := menuId
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateItem-%d", mid), func(c context.Context) error {
		return p.MenuCache.DeleteMenuItem(c, mid)
	})

	// 2) 受影响的 parent children 索引
	parents := []int64{newParentID}
	if oldParentID >= 0 && oldParentID != newParentID {
		parents = append(parents, oldParentID)
	}
	cid, aid := companyId, agentId
	pps := parents
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateChildren-c%d-a%d", cid, aid), func(c context.Context) error {
		return p.MenuCache.DeleteChildrenIndexes(c, cid, aid, pps)
	})

	// 3) 新增菜单时 all 索引也变化
	if isAdd {
		p.asyncDelete(ctx, fmt.Sprintf("InvalidateAll-c%d-a%d", cid, aid), func(c context.Context) error {
			return p.MenuCache.DeleteAllIndex(c, cid, aid)
		})
	}
}

// InvalidateMenuItems 批量失效菜单 item（用于排序/批量更新场景）
func (p *MenuCacheSync) InvalidateMenuItems(ctx context.Context, ids []int64) {
	if len(ids) == 0 {
		return
	}
	idsCopy := append([]int64(nil), ids...)
	p.asyncDelete(ctx, "InvalidateMenuItems", func(c context.Context) error {
		return p.MenuCache.DeleteMenuItems(c, idsCopy)
	})
}

// InvalidateChildrenIndexes 批量失效 parent children 索引
func (p *MenuCacheSync) InvalidateChildrenIndexes(ctx context.Context, companyId, agentId int64, parentIds []int64) {
	if len(parentIds) == 0 {
		return
	}
	pps := uniqInt64(parentIds)
	if len(pps) == 0 {
		return
	}
	cid, aid := companyId, agentId
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateChildrenIndexes-c%d-a%d", cid, aid), func(c context.Context) error {
		return p.MenuCache.DeleteChildrenIndexes(c, cid, aid, pps)
	})
}

// InvalidateAllIndex 失效 (company, agent) 维度的全集索引
func (p *MenuCacheSync) InvalidateAllIndex(ctx context.Context, companyId, agentId int64) {
	cid, aid := companyId, agentId
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateAllIndex-c%d-a%d", cid, aid), func(c context.Context) error {
		return p.MenuCache.DeleteAllIndex(c, cid, aid)
	})
}

// InvalidateOnDelete 在删除菜单（含递归子菜单）后清理相关缓存
// deletedMenu：被直接删除的菜单（必填，提供 ParentID/CompanyID/AgentID）
// recursivelyDeletedIds：递归删除的子菜单 ID（不含 deletedMenu.ID）；当类型为子菜单时由 logic 层 BFS 收集
// recursivelyDeletedParentIds：递归删除子菜单的 parentId 集合（用于失效 children 索引）
func (p *MenuCacheSync) InvalidateOnDelete(ctx context.Context, deletedMenu *model.TgBotMenu,
	recursivelyDeletedIds []int64, recursivelyDeletedParentIds []int64) {
	if deletedMenu == nil {
		return
	}
	cid, aid := deletedMenu.CompanyID, deletedMenu.AgentID

	// 1) 删除 item:{deletedMenu.ID} + 递归子菜单 items
	allItemIds := append([]int64{deletedMenu.ID}, recursivelyDeletedIds...)
	itemsCopy := append([]int64(nil), allItemIds...)
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateOnDelete-items-%d", deletedMenu.ID), func(c context.Context) error {
		return p.MenuCache.DeleteMenuItems(c, itemsCopy)
	})

	// 2) DEL 直接父的 children 索引 + 所有递归删除节点作为 parentId 的 children 索引
	parents := []int64{deletedMenu.ParentID}
	parents = append(parents, recursivelyDeletedParentIds...)
	parents = append(parents, deletedMenu.ID) // 自身作为 parent 的索引也清掉（若有）
	parentsCopy := uniqInt64(parents)
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateOnDelete-children-c%d-a%d", cid, aid), func(c context.Context) error {
		return p.MenuCache.DeleteChildrenIndexes(c, cid, aid, parentsCopy)
	})

	// 3) all 索引（菜单数减少）
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateOnDelete-all-c%d-a%d", cid, aid), func(c context.Context) error {
		return p.MenuCache.DeleteAllIndex(c, cid, aid)
	})
}

// ============================ Bot Token Cache ============================

// asyncSetBotInfo 异步写 bot info（关键操作：队列满时降级同步）
func (p *MenuCacheSync) asyncSetBotInfo(ctx context.Context, token string, info *model.TgBotToken) {
	if token == "" {
		return
	}
	if err := p.async.Do(ctx, func(asyncCtx context.Context) {
		timeoutCtx, cancel := trace.NewContextWithTraceAndTimeout(asyncCtx, 2*time.Second)
		defer cancel()
		if err := p.BotTokenCache.SetBotInfo(timeoutCtx, token, info); err != nil {
			p.recordFailCount("asyncSetBotInfo", err)
			logx.WithContext(timeoutCtx).Errorf("MenuCacheSync asyncSetBotInfo err token(%s) err(%+v)", base.MaskToken(token), err)
			return
		}
		atomic.AddInt64(&p.metrics.SuccessCount, 1)
	}); err != nil {
		p.recordQueueFullCount("asyncSetBotInfo")
		syncCtx, cancel := trace.NewContextWithTraceAndTimeout(ctx, 2*time.Second)
		defer cancel()
		if syncErr := p.BotTokenCache.SetBotInfo(syncCtx, token, info); syncErr != nil {
			logx.WithContext(syncCtx).Errorf("MenuCacheSync asyncSetBotInfo fallback sync err token(%s) err(%+v)", base.MaskToken(token), syncErr)
		}
	}
}

// loadAndCacheBotInfoFromDB 从 DB 加载 bot info 并异步缓存
// 返回 nil 表示不存在（已写哨兵）
func (p *MenuCacheSync) loadAndCacheBotInfoFromDB(ctx context.Context, token string) (*model.TgBotToken, error) {
	dbCtx, cancel := trace.NewContextWithTraceAndTimeout(ctx, 2*time.Second)
	defer cancel()

	info, err := p.BotTokensDao.FindByToken(dbCtx, token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			p.asyncSetBotInfo(ctx, token, nil)
			return nil, nil
		}
		return nil, err
	}
	p.asyncSetBotInfo(ctx, token, info)
	return info, nil
}

// singleflightLoadBotInfo singleflight + 回源
func (p *MenuCacheSync) singleflightLoadBotInfo(ctx context.Context, token string) (*model.TgBotToken, error) {
	res, err := p.sf.Do(fmt.Sprintf(sfBotToken, token), func() (interface{}, error) {
		// 双重检查：可能在排队期间已被别的请求填回缓存
		if cached, hit, cErr := p.BotTokenCache.GetBotInfo(ctx, token); cErr == nil && hit {
			return cached, nil
		}
		return p.loadAndCacheBotInfoFromDB(ctx, token)
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	info, ok := res.(*model.TgBotToken)
	if !ok {
		return nil, nil
	}
	return info, nil
}

// GetBotInfoByToken 取单 bot info；不存在返回 (nil, nil)
func (p *MenuCacheSync) GetBotInfoByToken(ctx context.Context, token string) (*model.TgBotToken, error) {
	if token == "" {
		return nil, nil
	}
	info, hit, err := p.BotTokenCache.GetBotInfo(ctx, token)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetBotInfoByToken cache err token(%s) err(%+v)", base.MaskToken(token), err)
	} else if hit {
		return info, nil
	}
	return p.singleflightLoadBotInfo(ctx, token)
}

// InvalidateBotInfo 单 token 失效（异步删除 + 队列满降级同步）
func (p *MenuCacheSync) InvalidateBotInfo(ctx context.Context, token string) {
	if token == "" {
		return
	}
	t := token
	p.asyncDelete(ctx, fmt.Sprintf("InvalidateBotInfo-%s", t), func(c context.Context) error {
		return p.BotTokenCache.DeleteBotInfo(c, t)
	})
}

// InvalidateBotInfos 批量失效（用于 token 变更等场景，需同时失效旧/新 token）
func (p *MenuCacheSync) InvalidateBotInfos(ctx context.Context, tokens []string) {
	if len(tokens) == 0 {
		return
	}
	tks := uniqString(tokens)
	if len(tks) == 0 {
		return
	}
	p.asyncDelete(ctx, "InvalidateBotInfos", func(c context.Context) error {
		return p.BotTokenCache.DeleteBotInfos(c, tks)
	})
}

// uniqString 简单去重 + 过滤空值
func uniqString(in []string) []string {
	if len(in) == 0 {
		return in
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// uniqInt64 简单去重
func uniqInt64(in []int64) []int64 {
	if len(in) == 0 {
		return in
	}
	seen := make(map[int64]struct{}, len(in))
	out := make([]int64, 0, len(in))
	for _, v := range in {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
