package model

import "gorm.io/gorm"

// CommunityAgentBindingKey is the singleton key that records which Agent owns
// the Community edition's single admission slot.
const CommunityAgentBindingKey = "community_agent"

// EditionBinding persists edition-level admission state. Community binds one
// Agent ID; Enterprise currently does not write this table.
type EditionBinding struct {
	gorm.Model
	Key     string `gorm:"size:64;uniqueIndex;not null;comment:配置键"`
	AgentID string `gorm:"size:128;not null;comment:Community 绑定的 Agent"`
}

func (EditionBinding) TableName() string { return "s_edition_binding" }
