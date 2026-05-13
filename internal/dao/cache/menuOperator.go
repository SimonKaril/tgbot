package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"git.168tzi.com/cash/common/utils"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	// menuItemKey 单菜单原子单元 cache key（含 menu + 全语言 content）
	menuItemKey = "cash:tgbot:menu:item:%d"
	// menuChildrenIndexKey 子菜单 ID 索引（按 parentId 维度）
	menuChildrenIndexKey = "cash:tgbot:menu:children:c%d:a%d:p%d"
	// menuAllIndexKey 全集索引（per company/agent）
	menuAllIndexKey = "cash:tgbot:menu:all:c%d:a%d"

	// 哨兵值，区别于 redis.Nil 与正常 JSON
	emptySentinel = "__nil__"
	// 哨兵 TTL（秒），防穿透
	sentinelExpire = 60
	// 哨兵抖动上限（秒）
	sentinelJitter = 30
)

// MenuItem 单菜单的原子缓存单元，包含菜单基本信息及全语言 content
type MenuItem struct {
	Menu    *model.TgBotMenu        `json:"menu"`
	Content *model.TgBotMenuContent `json:"content,omitempty"`
}

type menuOpr struct {
	rdsCli      *redis.Redis
	cacheExpire int // 基础 TTL（秒）
	jitter      int // 防雪崩抖动上限（秒）
}

// NewMenuOpr 创建 MenuCache 实例
func NewMenuOpr(cli *redis.Redis, expire, jitter int) MenuCache {
	if expire <= 0 {
		expire = 1800
	}
	if jitter < 0 {
		jitter = 0
	}
	opr := &menuOpr{
		rdsCli:      cli,
		cacheExpire: expire,
		jitter:      jitter,
	}
	if !opr.rdsCli.Ping() {
		logx.Errorf("menuOpr redis connection error")
		panic(0)
	}
	return opr
}

var _ MenuCache = (*menuOpr)(nil)

// expireWithJitter 返回带随机抖动的过期时间（秒）
func (p *menuOpr) expireWithJitter() int {
	if p.jitter <= 0 {
		return p.cacheExpire
	}
	return p.cacheExpire + utils.GetRandomNumber(0, p.jitter)
}

// sentinelExpireWithJitter 哨兵 TTL + 抖动
func sentinelExpireWithJitter() int {
	return sentinelExpire + utils.GetRandomNumber(0, sentinelJitter)
}

func getMenuItemKey(menuId int64) string {
	return fmt.Sprintf(menuItemKey, menuId)
}

func getMenuChildrenIndexKey(companyId, agentId, parentId int64) string {
	return fmt.Sprintf(menuChildrenIndexKey, companyId, agentId, parentId)
}

func getMenuAllIndexKey(companyId, agentId int64) string {
	return fmt.Sprintf(menuAllIndexKey, companyId, agentId)
}

// SetMenuItem 缓存单菜单 item；item 为 nil 时写入哨兵值（防穿透）
func (p *menuOpr) SetMenuItem(ctx context.Context, menuId int64, item *MenuItem) error {
	key := getMenuItemKey(menuId)
	if item == nil || item.Menu == nil {
		return p.rdsCli.SetexCtx(ctx, key, emptySentinel, sentinelExpireWithJitter())
	}
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return p.rdsCli.SetexCtx(ctx, key, string(data), p.expireWithJitter())
}

// GetMenuItem 获取单菜单 item；hit=true 表示缓存命中（含哨兵），item==nil 且 hit=true 表示哨兵值
func (p *menuOpr) GetMenuItem(ctx context.Context, menuId int64) (*MenuItem, bool, error) {
	key := getMenuItemKey(menuId)
	val, err := p.rdsCli.GetCtx(ctx, key)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, false, err
	}
	if len(val) == 0 {
		return nil, false, nil
	}
	if val == emptySentinel {
		return nil, true, nil
	}
	item := new(MenuItem)
	if err := json.Unmarshal([]byte(val), item); err != nil {
		logx.WithContext(ctx).Errorf("GetMenuItem unmarshal err key(%s) err(%+v)", key, err)
		return nil, false, err
	}
	return item, true, nil
}

// MGetMenuItems 批量获取菜单 items；返回命中映射 + 未命中 IDs
// 注意：哨兵值会归入命中（值为 nil），不会出现在 misses 中
func (p *menuOpr) MGetMenuItems(ctx context.Context, ids []int64) (map[int64]*MenuItem, []int64, error) {
	result := make(map[int64]*MenuItem, len(ids))
	misses := make([]int64, 0)
	if len(ids) == 0 {
		return result, misses, nil
	}

	values := make([]string, len(ids))
	if err := p.rdsCli.PipelinedCtx(ctx, func(pipe redis.Pipeliner) error {
		cmds := make([]*redis.StringCmd, 0, len(ids))
		for _, id := range ids {
			cmds = append(cmds, pipe.Get(ctx, getMenuItemKey(id)))
		}
		_, err := pipe.Exec(ctx)
		if err != nil && !errors.Is(err, redis.Nil) {
			return err
		}
		for i, cmd := range cmds {
			v, e := cmd.Result()
			if e != nil && !errors.Is(e, redis.Nil) {
				logx.WithContext(ctx).Errorf("MGetMenuItems cmd err id(%d) err(%+v)", ids[i], e)
				continue
			}
			values[i] = v
		}
		return nil
	}); err != nil && !errors.Is(err, redis.Nil) {
		return nil, ids, err
	}

	for i, val := range values {
		id := ids[i]
		if len(val) == 0 {
			misses = append(misses, id)
			continue
		}
		if val == emptySentinel {
			result[id] = nil
			continue
		}
		item := new(MenuItem)
		if err := json.Unmarshal([]byte(val), item); err != nil {
			logx.WithContext(ctx).Errorf("MGetMenuItems unmarshal err id(%d) err(%+v)", id, err)
			misses = append(misses, id)
			continue
		}
		result[id] = item
	}
	return result, misses, nil
}

// SetMenuItems 批量缓存菜单 items（pipeline）
func (p *menuOpr) SetMenuItems(ctx context.Context, items []*MenuItem) error {
	if len(items) == 0 {
		return nil
	}
	return p.rdsCli.PipelinedCtx(ctx, func(pipe redis.Pipeliner) error {
		for _, item := range items {
			if item == nil || item.Menu == nil {
				continue
			}
			data, err := json.Marshal(item)
			if err != nil {
				logx.WithContext(ctx).Errorf("SetMenuItems marshal err menuId(%d) err(%+v)", item.Menu.ID, err)
				continue
			}
			expire := p.expireWithJitter()
			pipe.SetEx(ctx, getMenuItemKey(item.Menu.ID), string(data), time.Duration(expire)*time.Second)
		}
		_, err := pipe.Exec(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("SetMenuItems pipeline exec err(%+v)", err)
		}
		return err
	})
}

// DeleteMenuItem 删除单菜单 item
func (p *menuOpr) DeleteMenuItem(ctx context.Context, menuId int64) error {
	_, err := p.rdsCli.DelCtx(ctx, getMenuItemKey(menuId))
	return err
}

// DeleteMenuItems 批量删除菜单 items（pipeline）
func (p *menuOpr) DeleteMenuItems(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return p.rdsCli.PipelinedCtx(ctx, func(pipe redis.Pipeliner) error {
		for _, id := range ids {
			pipe.Del(ctx, getMenuItemKey(id))
		}
		_, err := pipe.Exec(ctx)
		if err != nil && !errors.Is(err, redis.Nil) {
			logx.WithContext(ctx).Errorf("DeleteMenuItems pipeline exec err(%+v)", err)
		}
		return err
	})
}

// SetChildrenIndex 设置子菜单 ID 索引（按 parentId 维度）；ids 已按 sort_order, sort_by 排序
func (p *menuOpr) SetChildrenIndex(ctx context.Context, companyId, agentId, parentId int64, ids []int64) error {
	key := getMenuChildrenIndexKey(companyId, agentId, parentId)
	expire := p.expireWithJitter()
	if len(ids) == 0 {
		// 空结果走短 TTL 哨兵，但 JSON 仍序列化为 []
		expire = sentinelExpireWithJitter()
	}
	data, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	return p.rdsCli.SetexCtx(ctx, key, string(data), expire)
}

// GetChildrenIndex 获取子菜单 ID 索引；hit=true 表示命中（空数组也算命中）
func (p *menuOpr) GetChildrenIndex(ctx context.Context, companyId, agentId, parentId int64) ([]int64, bool, error) {
	key := getMenuChildrenIndexKey(companyId, agentId, parentId)
	val, err := p.rdsCli.GetCtx(ctx, key)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, false, err
	}
	if len(val) == 0 {
		return nil, false, nil
	}
	var ids []int64
	if err := json.Unmarshal([]byte(val), &ids); err != nil {
		logx.WithContext(ctx).Errorf("GetChildrenIndex unmarshal err key(%s) err(%+v)", key, err)
		return nil, false, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return ids, true, nil
}

// DeleteChildrenIndex 删除子菜单 ID 索引
func (p *menuOpr) DeleteChildrenIndex(ctx context.Context, companyId, agentId, parentId int64) error {
	_, err := p.rdsCli.DelCtx(ctx, getMenuChildrenIndexKey(companyId, agentId, parentId))
	return err
}

// DeleteChildrenIndexes 批量删除子菜单 ID 索引
func (p *menuOpr) DeleteChildrenIndexes(ctx context.Context, companyId, agentId int64, parentIds []int64) error {
	if len(parentIds) == 0 {
		return nil
	}
	return p.rdsCli.PipelinedCtx(ctx, func(pipe redis.Pipeliner) error {
		for _, pid := range parentIds {
			pipe.Del(ctx, getMenuChildrenIndexKey(companyId, agentId, pid))
		}
		_, err := pipe.Exec(ctx)
		if err != nil && !errors.Is(err, redis.Nil) {
			logx.WithContext(ctx).Errorf("DeleteChildrenIndexes pipeline exec err(%+v)", err)
		}
		return err
	})
}

// SetAllIndex 设置全集索引
func (p *menuOpr) SetAllIndex(ctx context.Context, companyId, agentId int64, ids []int64) error {
	key := getMenuAllIndexKey(companyId, agentId)
	expire := p.expireWithJitter()
	if len(ids) == 0 {
		expire = sentinelExpireWithJitter()
	}
	data, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	return p.rdsCli.SetexCtx(ctx, key, string(data), expire)
}

// GetAllIndex 获取全集索引；hit=true 表示命中（空数组也算命中）
func (p *menuOpr) GetAllIndex(ctx context.Context, companyId, agentId int64) ([]int64, bool, error) {
	key := getMenuAllIndexKey(companyId, agentId)
	val, err := p.rdsCli.GetCtx(ctx, key)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, false, err
	}
	if len(val) == 0 {
		return nil, false, nil
	}
	var ids []int64
	if err := json.Unmarshal([]byte(val), &ids); err != nil {
		logx.WithContext(ctx).Errorf("GetAllIndex unmarshal err key(%s) err(%+v)", key, err)
		return nil, false, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return ids, true, nil
}

// DeleteAllIndex 删除全集索引
func (p *menuOpr) DeleteAllIndex(ctx context.Context, companyId, agentId int64) error {
	_, err := p.rdsCli.DelCtx(ctx, getMenuAllIndexKey(companyId, agentId))
	return err
}
