package agent

import (
	"context"
	stderrors "errors"
	"fmt"

	"beacon/pkg/contextx"
	"beacon/service/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// ErrCommunityAgentLimit means a new Agent arrived after the one free slot
	// was already consumed by a different Agent.
	ErrCommunityAgentLimit = stderrors.New("community edition allows only one agent")
	// ErrCommunityAgentBound means the Community slot is owned by another Agent.
	ErrCommunityAgentBound = stderrors.New("community edition is bound to another agent")
)

// Admit applies admission for a local/socket registration.
func (s *Service) Admit(agentID string) error {
	return s.AdmitWithTransport(agentID, false)
}

// AdmitWithTransport applies admission before a tunnel registration is
// accepted. tcp reports whether the listener is the multi-node TCP channel.
func (s *Service) AdmitWithTransport(agentID string, tcp bool) error {
	if agentID == "" || !contextx.IsValidAgentID(agentID) {
		return contextx.ErrInvalidAgentID
	}
	if s == nil || s.repo == nil {
		return nil
	}
	return s.admitAgent(agentID, tcp)
}

func (s *Service) admitCommunity(agentID string) error {
	ctx := context.Background()
	_, lookupErr := s.repo.Get(ctx, agentID)
	known := lookupErr == nil
	if lookupErr != nil && !stderrors.Is(lookupErr, gorm.ErrRecordNotFound) {
		return fmt.Errorf("lookup agent: %w", lookupErr)
	}

	bound, err := s.repo.CommunityAgent(ctx)
	if err != nil {
		return fmt.Errorf("read community binding: %w", err)
	}
	if bound != "" {
		if bound != agentID {
			return ErrCommunityAgentBound
		}
		return nil
	}
	if known {
		ok, bindErr := s.repo.BindCommunityAgent(ctx, agentID)
		if bindErr != nil {
			return fmt.Errorf("bind community agent: %w", bindErr)
		}
		if !ok {
			return ErrCommunityAgentBound
		}
		return nil
	}
	current, err := s.repo.Count(ctx)
	if err != nil {
		return fmt.Errorf("count agents: %w", err)
	}
	if !s.policy.AllowAgent(agentID, false, int(current)) {
		return ErrCommunityAgentLimit
	}
	ok, err := s.repo.BindCommunityAgent(ctx, agentID)
	if err != nil {
		return fmt.Errorf("bind community agent: %w", err)
	}
	if !ok {
		return ErrCommunityAgentBound
	}
	return nil
}

// AdmitReport applies admission to the HTTP report fallback. Unlike tunnel
// registration it never claims the Community slot: a report is accepted only
// for an Agent already admitted by a successful tunnel registration.
func (s *Service) AdmitReport(agentID string) error {
	if agentID == "" || !contextx.IsValidAgentID(agentID) {
		return contextx.ErrInvalidAgentID
	}
	if s == nil || s.repo == nil {
		return nil
	}
	return s.admitReportAgent(agentID)
}

// CommunityAgent returns the currently bound Community Agent ID, if any.
func (r *Repository) CommunityAgent(ctx context.Context) (string, error) {
	var binding model.EditionBinding
	err := r.DB.WithContext(ctx).
		Where("key = ?", model.CommunityAgentBindingKey).
		First(&binding).Error
	if stderrors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return binding.AgentID, nil
}

// BindCommunityAgent atomically claims the singleton Community slot. It
// returns true only when agentID owns the slot after the write.
func (r *Repository) BindCommunityAgent(ctx context.Context, agentID string) (bool, error) {
	binding := model.EditionBinding{
		Key:     model.CommunityAgentBindingKey,
		AgentID: agentID,
	}
	if err := r.DB.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&binding).Error; err != nil {
		return false, err
	}
	bound, err := r.CommunityAgent(ctx)
	if err != nil {
		return false, err
	}
	return bound == agentID, nil
}
