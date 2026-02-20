package db

import (
	"context"

	"git.168tzi.com/cash/common/database/mixin"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"gorm.io/gorm"
)

type tgBotTokensDaoOpr struct {
	mixin.SessionMixin
}

var _ TgBotTokensDao = (*tgBotTokensDaoOpr)(nil)

func NewTgBotTokensOpr(conn gorm.DB) TgBotTokensDao {
	opr := tgBotTokensDaoOpr{}
	opr.SetTable(model.TableNameTgBotToken)
	opr.SetConnection(conn)
	return &opr
}

// Insert 插入一条记录
func (p *tgBotTokensDaoOpr) Create(ctx context.Context, tgBotToken ...model.TgBotToken) error {
	return p.GetSessionContext(ctx).Create(&tgBotToken).Error
}

// FindOne 根据ID查找记录
func (p *tgBotTokensDaoOpr) FindOne(ctx context.Context, id int64) (*model.TgBotToken, error) {
	var result model.TgBotToken
	err := p.GetSessionContext(ctx).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindByCompanyIDAndAgentID 根据公司ID和代理ID查找记录（如果agentID为0则只按公司ID查）
func (p *tgBotTokensDaoOpr) FindByCompanyIDAndAgentIDAndBotId(ctx context.Context, companyID int64, agentID int64, botId int64) (*model.TgBotToken, error) {
	var result model.TgBotToken
	query := p.GetSessionContext(ctx).Where("company_id = ?", companyID).Where("id = ?", botId)

	if agentID > 0 {
		// 有代理ID，查询代理数据
		query = query.Where("agent_id = ? AND owner_type = ?", agentID, model.OwnerTypeAgent)
	} else {
		// 没有代理ID，查询公司数据
		query = query.Where("agent_id = 0 AND owner_type = ?", model.OwnerTypeCompany)
	}

	err := query.Find(&result).Error
	return &result, err
}

// FindByCompanyIDAndAgentIDAndBotType 根据公司ID和代理ID和BotType查找记录
func (p *tgBotTokensDaoOpr) FindByCompanyIDAndAgentIDAndBotType(ctx context.Context, companyID int64, agentID int64, botType int32) (*model.TgBotToken, error) {
	var result model.TgBotToken
	query := p.GetSessionContext(ctx).Where("company_id = ?", companyID)

	if agentID > 0 {
		// 有代理ID，查询代理数据
		query = query.Where("agent_id = ? AND owner_type = ?", agentID, model.OwnerTypeAgent)
	} else {
		// 没有代理ID，查询公司数据
		query = query.Where("agent_id = 0 AND owner_type = ?", model.OwnerTypeCompany)
	}

	err := query.Where("bot_type = ?", botType).Find(&result).Error
	return &result, err
}

// FindByCompanyIDAndAgentIDAndToken 根据公司ID和代理ID和Token查找记录
func (p *tgBotTokensDaoOpr) FindByCompanyIDAndAgentIDAndToken(ctx context.Context, companyID int64, agentID int64, token string) (*model.TgBotToken, error) {
	var result model.TgBotToken
	query := p.GetSessionContext(ctx).Where("company_id = ?", companyID).Where("agent_id = ?", agentID)
	err := query.Where("bot_token = ?", token).Find(&result).Error
	return &result, err
}

// FindByToken 根据Token查找记录
func (p *tgBotTokensDaoOpr) FindByToken(ctx context.Context, token string) (*model.TgBotToken, error) {
	var result model.TgBotToken
	err := p.GetSessionContext(ctx).Where("bot_token = ?", token).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindByBotType 根据BotType查找记录
func (p *tgBotTokensDaoOpr) FindByBotType(ctx context.Context, botType int32) ([]*model.TgBotToken, error) {
	var result []*model.TgBotToken
	err := p.GetSessionContext(ctx).Where("bot_type = ?", botType).Find(&result).Error
	return result, err
}

// Update 更新记录
func (p *tgBotTokensDaoOpr) Update(ctx context.Context, data model.TgBotToken) error {
	return p.GetSessionContext(ctx).Model(&model.TgBotToken{}).Where("id = ?", data.ID).Updates(data).Error
}

// UpdateStatus 更新状态
func (p *tgBotTokensDaoOpr) UpdateStatus(ctx context.Context, id int64, status int, updateBy int64, updateByAccount string) error {
	return p.GetSessionContext(ctx).Model(&model.TgBotToken{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":            status,
		"update_by":         updateBy,
		"update_by_account": updateByAccount,
	}).Error
}

// UpdateToken 更新BotToken
func (p *tgBotTokensDaoOpr) UpdateToken(ctx context.Context, data model.TgBotToken) error {
	return p.GetSessionContext(ctx).Model(&model.TgBotToken{}).Where("company_id = ?", data.CompanyID).Where("agent_id = ?", data.AgentID).Where("id = ?", data.ID).Updates(map[string]interface{}{
		"bot_token":         data.BotToken,
		"update_by":         data.UpdateBy,
		"bot_name":          data.BotName,
		"update_by_account": data.UpdateByAccount,
	}).Error
}

// Delete 删除记录
func (p *tgBotTokensDaoOpr) Delete(ctx context.Context, id int64) error {
	return p.GetSessionContext(ctx).Delete(&model.TgBotToken{}, id).Error
}

// FindAllEnabled retrieves all enabled xbot tokens with pagination
func (p *tgBotTokensDaoOpr) FindAllEnabled(ctx context.Context, offset int64, pageSize int) ([]*model.TgBotToken, error) {
	var result []*model.TgBotToken
	err := p.GetSessionContext(ctx).
		Where("status = ?", 1). // 1 means enabled
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&result).Error
	return result, err
}

// SearchBotList 搜索 Bot 列表（支持分页）
// companyID 必填，其他参数可选
func (p *tgBotTokensDaoOpr) SearchBotList(ctx context.Context, userType users.UserType, companyID, userID int64, agentIDs []int64, status []int32, botType []int32, defLang []string, updateByAccount string, startTime, endTime int64, searchTimeType int32, page, pageSize int32) ([]*model.TgBotToken, int64, error) {
	var result []*model.TgBotToken
	var total int64

	query := p.GetSessionContext(ctx)

	// 公司 ID 必填，始终添加此条件
	query = query.Where("company_id = ?", companyID)

	if len(agentIDs) > 0 {
		query = query.Where("agent_id IN ?", agentIDs)
	}
	if userType == users.UserType_UserTypeAgent {
		query = query.Where("owner_type = ?", model.OwnerTypeAgent)
	}

	// 状态过滤（可选）
	if len(status) > 0 {
		query = query.Where("status IN ?", status)
	}

	// Bot 类型过滤（可选）
	if len(botType) > 0 {
		query = query.Where("bot_type IN ?", botType)
	}

	// 默认语言过滤（可选）
	if len(defLang) > 0 {
		query = query.Where("def_lang IN ?", defLang)
	}

	// 更新者账号模糊查询（可选）
	if updateByAccount != "" {
		query = query.Where("update_by_account LIKE ?", "%"+updateByAccount+"%")
	}

	// 时间范围过滤（可选，需要同时提供开始和结束时间）
	if startTime > 0 && endTime > 0 {
		if searchTimeType == 1 {
			// 按创建时间搜索
			query = query.Where("created_at >= ? AND created_at <= ?", startTime, endTime)
		} else if searchTimeType == 2 {
			// 按更新时间搜索
			query = query.Where("updated_at >= ? AND updated_at <= ?", startTime, endTime)
		}
	}

	// 先查询总数
	if err := query.Model(&model.TgBotToken{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页参数
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // 限制最大页面大小
	}
	offset := (page - 1) * pageSize

	// 查询数据，排序：最新更新的在前
	err := query.Order("updated_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&result).Error

	return result, total, err
}
