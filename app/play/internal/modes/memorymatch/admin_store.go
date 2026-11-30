package memorymatch

import (
	"context"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// MemoryMatchGlobalRuleRow 对对碰全局玩法规则（固定 id=1）。
type MemoryMatchGlobalRuleRow struct {
	ID                   int64     `gorm:"column:id;primaryKey;comment:主键（固定为 1）" json:"id"`
	Name                 string    `gorm:"column:name;size:64;not null;comment:全局规则名称" json:"name"`
	PairProbabilityMode  int64     `gorm:"column:pair_probability_mode;not null;default:0;comment:碰数概率模式：0=自然发牌（兼容旧模式），1=按配箱数量精确分配" json:"pairProbabilityMode"`
	InitialHandCount     int64     `gorm:"column:initial_hand_count;not null;default:9;comment:初始手牌数（牌桌最多 9 格）" json:"initialHandCount"`
	PairSize             int64     `gorm:"column:pair_size;not null;default:2;comment:几张成碰（2-6）" json:"pairSize"`
	ReplenishCount       int64     `gorm:"column:replenish_count;not null;default:1;comment:每次成碰后的补牌数（0-54）" json:"replenishCount"`
	SecondDestinyEnabled int64     `gorm:"column:second_destiny_enabled;not null;default:1;comment:第二命运开关：1=开启，0=关闭" json:"secondDestinyEnabled"`
	DestinyDoubleEnabled int64     `gorm:"column:destiny_double_enabled;not null;default:1;comment:天命双倍开关：1=开启，0=关闭" json:"destinyDoubleEnabled"`
	DestinyIncome        int64     `gorm:"column:destiny_income;not null;default:1;comment:出天命收益：出现第一命运图案时增加的收益/吉祥数" json:"destinyIncome"`
	DoubleDestinyBuff    int64     `gorm:"column:double_destiny_buff;not null;default:1;comment:双倍碰天命 buff 数值" json:"doubleDestinyBuff"`
	DestinyReplenishCost int64     `gorm:"column:destiny_replenish_cost;not null;default:1;comment:天命补牌消耗" json:"destinyReplenishCost"`
	ResumeEnabled        int64     `gorm:"column:resume_enabled;not null;default:1;comment:中断续玩开关：1=开启，0=关闭" json:"resumeEnabled"`
	HostModeEnabled      int64     `gorm:"column:host_mode_enabled;not null;default:1;comment:播主/擂主模式开关：1=开启，0=关闭" json:"hostModeEnabled"`
	HostMinPairs         int64     `gorm:"column:host_min_pairs;not null;default:6;comment:成为擂主所需的最低总碰数（host_mode_enabled=0 时不生效）" json:"hostMinPairs"`
	HostShareBps         int64     `gorm:"column:host_share_bps;not null;default:50;comment:擂主分成比例，万分比（50=0.50%，10000=100%）" json:"hostShareBps"`
	RevenueBase          int64     `gorm:"column:revenue_base;not null;default:1;comment:擂主收益计算基准：1=实付金额，2=单抽标价" json:"revenueBase"`
	LedgerType           int64     `gorm:"column:ledger_type;not null;default:0;comment:资金流水类型（透传记账，0=默认）" json:"ledgerType"`
	Status               int64     `gorm:"column:status;not null;default:1;comment:状态：1=启用，0=停用" json:"status"`
	CreatedAt            time.Time `gorm:"column:created_at;comment:创建时间" json:"createdAt"`
	UpdatedAt            time.Time `gorm:"column:updated_at;comment:更新时间" json:"updatedAt"`
}

func (MemoryMatchGlobalRuleRow) TableName() string { return "memory_match_global_rules" }

// MemoryMatchDeckTemplateRow 对对碰牌堆模板。
type MemoryMatchDeckTemplateRow struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"`
	Name       string    `gorm:"column:name;size:64;not null" json:"name"`
	Status     int64     `gorm:"column:status;not null;default:1" json:"status"`
	TotalCards int64     `gorm:"column:total_cards;not null;default:54" json:"totalCards"`
	Weight     int64     `gorm:"column:weight;not null;default:0" json:"weight"`
	ConfigJSON string    `gorm:"column:config_json;type:json" json:"configJson"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (MemoryMatchDeckTemplateRow) TableName() string { return "memory_match_deck_templates" }

// MemoryMatchAppearanceRow 对对碰外观池。
type MemoryMatchAppearanceRow struct {
	ID             int64     `gorm:"column:id;primaryKey" json:"id"`
	AppearanceType int64     `gorm:"column:appearance_type;not null;default:1" json:"appearanceType"`
	Name           string    `gorm:"column:name;size:64;not null" json:"name"`
	ImageURL       string    `gorm:"column:image_url;size:512;not null;default:''" json:"imageUrl"`
	BackImageURL   string    `gorm:"column:back_image_url;size:512;not null;default:''" json:"backImageUrl"`
	Status         int64     `gorm:"column:status;not null;default:1" json:"status"`
	Free           int64     `gorm:"column:free;not null;default:1" json:"free"`
	ExchangePoints string    `gorm:"column:exchange_points;type:decimal(12,2);not null;default:0" json:"exchangePoints"`
	FunctionType   string    `gorm:"column:function_type;size:64;not null;default:''" json:"functionType"`
	FunctionConfig string    `gorm:"column:function_config;size:1024;not null;default:''" json:"functionConfig"`
	Weight         int64     `gorm:"column:weight;not null;default:0" json:"weight"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (MemoryMatchAppearanceRow) TableName() string { return "memory_match_appearances" }

// MemoryMatchConfigExtRow 是 memory_match_configs 的扩展列（全局规则/跟随开关）。
// 该表原有字段仍由 goctl 生成的 MemoryMatchConfigs 使用，这里只补充新增列。
type MemoryMatchConfigExtRow struct {
	ID                   int64 `gorm:"column:id;primaryKey" json:"id"`
	FollowGlobal         int64 `gorm:"column:follow_global;not null;default:1" json:"followGlobal"`
	InitialHandSize      int64 `gorm:"column:initial_hand_size;not null;default:9" json:"initialHandSize"`
	PairSize             int64 `gorm:"column:pair_size;not null;default:2" json:"pairSize"`
	ReplenishCount       int64 `gorm:"column:replenish_count;not null;default:1" json:"replenishCount"`
	DestinyDoubleEnabled int64 `gorm:"column:destiny_double_enabled;not null;default:1" json:"destinyDoubleEnabled"`
	DestinyIncome        int64 `gorm:"column:destiny_income;not null;default:1" json:"destinyIncome"`
	DoubleDestinyBuff    int64 `gorm:"column:double_destiny_buff;not null;default:1" json:"doubleDestinyBuff"`
	DestinyReplenishCost int64 `gorm:"column:destiny_replenish_cost;not null;default:1" json:"destinyReplenishCost"`
	ResumeEnabled        int64 `gorm:"column:resume_enabled;not null;default:1" json:"resumeEnabled"`
	HostModeEnabled      int64 `gorm:"column:host_mode_enabled;not null;default:1" json:"hostModeEnabled"`
}

func (MemoryMatchConfigExtRow) TableName() string { return "memory_match_configs" }

// MemoryMatchAdminStore 对对碰管理后台存储。
type MemoryMatchAdminStore struct {
	db *gorm.DB
}

func NewMemoryMatchAdminStore(db *gorm.DB) *MemoryMatchAdminStore {
	return &MemoryMatchAdminStore{db: db}
}

// EnsureMemoryMatchAdminSeed 建表并写入默认规则/牌堆/外观。
// 正式环境也可直接执行 script/split/07_gacha_play.sql；这里保证 clone 后可直接使用。
func EnsureMemoryMatchAdminSeed(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&MemoryMatchGlobalRuleRow{},
		&MemoryMatchDeckTemplateRow{},
		&MemoryMatchAppearanceRow{},
		&MemoryMatchConfigExtRow{},
	); err != nil {
		return err
	}

	var ruleCount int64
	if err := db.Model(&MemoryMatchGlobalRuleRow{}).Where("id = ?", 1).Count(&ruleCount).Error; err != nil {
		return err
	}
	if ruleCount == 0 {
		now := time.Now()
		rule := MemoryMatchGlobalRuleRow{
			ID:                   1,
			Name:                 "默认全局规则",
			PairProbabilityMode:  0,
			InitialHandCount:     9,
			PairSize:             2,
			ReplenishCount:       1,
			SecondDestinyEnabled: 1,
			DestinyDoubleEnabled: 1,
			DestinyIncome:        1,
			DoubleDestinyBuff:    1,
			DestinyReplenishCost: 1,
			ResumeEnabled:        1,
			HostModeEnabled:      1,
			HostMinPairs:         6,
			HostShareBps:         50,
			RevenueBase:          1,
			LedgerType:           0,
			Status:               1,
			CreatedAt:            now,
			UpdatedAt:            now,
		}
		if err := db.Create(&rule).Error; err != nil {
			return err
		}
	}

	var deckCount int64
	if err := db.Model(&MemoryMatchDeckTemplateRow{}).Count(&deckCount).Error; err != nil {
		return err
	}
	if deckCount == 0 {
		now := time.Now()
		if err := db.Create(&MemoryMatchDeckTemplateRow{
			ID: 1, Name: "默认卡组", Status: 1, TotalCards: 54, Weight: 0,
			ConfigJSON: "{}", CreatedAt: now, UpdatedAt: now,
		}).Error; err != nil {
			return err
		}
	}

	var appearanceCount int64
	if err := db.Model(&MemoryMatchAppearanceRow{}).Count(&appearanceCount).Error; err != nil {
		return err
	}
	if appearanceCount == 0 {
		now := time.Now()
		rows := []MemoryMatchAppearanceRow{
			{ID: 1, AppearanceType: 2, Name: "默认卡背", Status: 1, Free: 1, ExchangePoints: "0.00", CreatedAt: now, UpdatedAt: now},
		}
		for i := 1; i <= 9; i++ {
			rows = append(rows, MemoryMatchAppearanceRow{
				ID: int64(i + 1), AppearanceType: 1, Name: strconv.Itoa(i), Status: 1, Free: 1,
				ExchangePoints: "0.00", CreatedAt: now, UpdatedAt: now,
			})
		}
		if err := db.Create(&rows).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *MemoryMatchAdminStore) GetGlobalRules(ctx context.Context) (*MemoryMatchGlobalRuleRow, error) {
	var row MemoryMatchGlobalRuleRow
	if err := s.db.WithContext(ctx).Where("id = ?", 1).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// GetConfigExt 读取某个赏池的对对碰扩展规则。
func (s *MemoryMatchAdminStore) GetConfigExt(ctx context.Context, configID int64) (*MemoryMatchConfigExtRow, error) {
	var row MemoryMatchConfigExtRow
	if err := s.db.WithContext(ctx).Where("id = ?", configID).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// SyncFollowingConfigs 保存全局规则时同步所有 follow_global=1 的赏池配置。
// 只更新本仓规则快照会读取的字段；已购会话使用 rules_json 快照，不受影响。
func (s *MemoryMatchAdminStore) SyncFollowingConfigs(ctx context.Context, rule *MemoryMatchGlobalRuleRow) error {
	if rule == nil {
		return nil
	}
	championMin := rule.HostMinPairs
	championBps := rule.HostShareBps
	if rule.HostModeEnabled != 1 {
		championMin, championBps = 0, 0
	}
	updates := map[string]any{
		"second_destiny_enabled":   rule.SecondDestinyEnabled,
		"initial_hand_size":        rule.InitialHandCount,
		"pair_size":                rule.PairSize,
		"replenish_count":          rule.ReplenishCount,
		"destiny_double_enabled":   rule.DestinyDoubleEnabled,
		"destiny_income":           rule.DestinyIncome,
		"double_destiny_buff":      rule.DoubleDestinyBuff,
		"destiny_replenish_cost":   rule.DestinyReplenishCost,
		"resume_enabled":           rule.ResumeEnabled,
		"host_mode_enabled":        rule.HostModeEnabled,
		"champion_min_total_pairs": championMin,
		"champion_share_bps":       championBps,
		"updated_at":               time.Now(),
	}
	return s.db.WithContext(ctx).
		Table("memory_match_configs").
		Where("follow_global = ?", 1).
		Updates(updates).Error
}

func (s *MemoryMatchAdminStore) SaveGlobalRules(ctx context.Context, row *MemoryMatchGlobalRuleRow) error {
	row.ID = 1
	row.UpdatedAt = time.Now()
	return s.db.WithContext(ctx).Save(row).Error
}

func (s *MemoryMatchAdminStore) ListDeckTemplates(ctx context.Context, keyword string, status int64, page, pageSize int) ([]MemoryMatchDeckTemplateRow, int64, error) {
	query := s.db.WithContext(ctx).Model(&MemoryMatchDeckTemplateRow{})
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if status >= 0 {
		query = query.Where("status = ?", status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []MemoryMatchDeckTemplateRow
	err := query.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	return rows, total, err
}

func (s *MemoryMatchAdminStore) SaveDeckTemplate(ctx context.Context, row *MemoryMatchDeckTemplateRow) error {
	now := time.Now()
	row.UpdatedAt = now
	if row.ID == 0 {
		row.CreatedAt = now
		return s.db.WithContext(ctx).Create(row).Error
	}
	return s.db.WithContext(ctx).Save(row).Error
}

func (s *MemoryMatchAdminStore) DeleteDeckTemplate(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Delete(&MemoryMatchDeckTemplateRow{}, id).Error
}

func (s *MemoryMatchAdminStore) ListAppearances(ctx context.Context, appearanceType, status int64, keyword string, page, pageSize int) ([]MemoryMatchAppearanceRow, int64, error) {
	query := s.db.WithContext(ctx).Model(&MemoryMatchAppearanceRow{})
	if appearanceType >= 0 {
		query = query.Where("appearance_type = ?", appearanceType)
	}
	if status >= 0 {
		query = query.Where("status = ?", status)
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []MemoryMatchAppearanceRow
	err := query.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	return rows, total, err
}

func (s *MemoryMatchAdminStore) SaveAppearance(ctx context.Context, row *MemoryMatchAppearanceRow) error {
	now := time.Now()
	row.UpdatedAt = now
	if row.ID == 0 {
		row.CreatedAt = now
		return s.db.WithContext(ctx).Create(row).Error
	}
	return s.db.WithContext(ctx).Save(row).Error
}

func (s *MemoryMatchAdminStore) DeleteAppearance(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Delete(&MemoryMatchAppearanceRow{}, id).Error
}
