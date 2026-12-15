//go:build !enterprise

package agent

import (
	"context"
	"fmt"
)

func (s *Service) admitAgent(agentID string, _ bool) error {
	return s.admitCommunity(agentID)
}

func (s *Service) admitReportAgent(agentID string) error {
	bound, err := s.repo.CommunityAgent(context.Background())
	if err != nil {
		return fmt.Errorf("read community binding: %w", err)
	}
	if bound == "" || bound != agentID {
		return ErrCommunityAgentBound
	}
	return nil
}
