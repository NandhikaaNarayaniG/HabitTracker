package badge

import (
	"context"

	"habittracker/backend/internal/domain"
)

// Service handles badge assignment based on configurable rules (no user-specific logic).
type Service struct {
	repo     domain.BadgeRepository
	rules    []domain.BadgeRule // Configurable streak milestones
}

// NewService returns a new badge service. Rules define streak milestones (e.g. 3, 7, 30 days).
func NewService(repo domain.BadgeRepository, rules []domain.BadgeRule) *Service {
	if rules == nil {
		rules = defaultBadgeRules()
	}
	return &Service{repo: repo, rules: rules}
}

// CheckAndGrantStreakBadges grants any milestone badges the user has not yet earned (idempotent).
func (s *Service) CheckAndGrantStreakBadges(ctx context.Context, userID string, currentStreak int) error {
	for _, rule := range s.rules {
		if currentStreak < rule.StreakMilestone {
			continue
		}
		has, err := s.repo.HasBadge(ctx, userID, rule.ID)
		if err != nil {
			return err
		}
		if has {
			continue
		}
		if err := s.repo.Grant(ctx, userID, rule.ID); err != nil {
			return err
		}
	}
	return nil
}

// ListUserBadges returns badges earned by the user with rule details (name, description) and earned_at.
func (s *Service) ListUserBadges(ctx context.Context, userID string) ([]*domain.BadgeWithEarned, error) {
	earned, err := s.repo.ListUserBadges(ctx, userID)
	if err != nil {
		return nil, err
	}
	ruleByID := make(map[string]domain.BadgeRule)
	for _, r := range s.rules {
		ruleByID[r.ID] = r
	}
	out := make([]*domain.BadgeWithEarned, 0, len(earned))
	for _, ub := range earned {
		rule := ruleByID[ub.BadgeID]
		out = append(out, &domain.BadgeWithEarned{
			BadgeRule: rule,
			EarnedAt:  &ub.EarnedAt,
		})
	}
	return out, nil
}

// GetRules returns the configurable badge rules (read-only).
func (s *Service) GetRules() []domain.BadgeRule {
	return s.rules
}

// defaultBadgeRules returns default streak milestones; override via NewService(repo, customRules).
func defaultBadgeRules() []domain.BadgeRule {
	return []domain.BadgeRule{
		{ID: "streak_3", Name: "Getting Started", Description: "3-day focus streak", StreakMilestone: 3},
		{ID: "streak_7", Name: "Week Warrior", Description: "7-day focus streak", StreakMilestone: 7},
		{ID: "streak_14", Name: "Two Week Champion", Description: "14-day focus streak", StreakMilestone: 14},
		{ID: "streak_30", Name: "Monthly Master", Description: "30-day focus streak", StreakMilestone: 30},
	}
}
