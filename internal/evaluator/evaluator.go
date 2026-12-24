package evaluator

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/rs/zerolog"
	"pkg.icikowski.pl/quiver/sets"

	"git.sr.ht/~icikowski/account-center/internal/model"
	"git.sr.ht/~icikowski/account-center/internal/shared/xlog"
	"git.sr.ht/~icikowski/account-center/internal/store"
)

const evaluationCacheTTL = 24 * time.Hour

// Evaluator represents a component that can evaluate the effective access levels for services based on a catalog and
// user information.
type Evaluator interface {
	// Evaluate determines the effective access level for available services based on the user's data.
	Evaluate(
		ctx context.Context,
		catalogProvider model.Reloader[model.Catalog],
		user model.User,
	) []model.EffectiveService

	// Explain determines the effective access level for available services based on the user's data and returns the
	// reasoning for each service the user has access to.
	Explain(
		ctx context.Context,
		catalogProvider model.Reloader[model.Catalog],
		user model.User,
	) []model.ServiceExplanation
}

type evaluator struct {
	store store.EvaluationStore
	log   zerolog.Logger
}

// New creates a new [Evaluator] instance with the provided logger and cached evaluations store.
func New(log zerolog.Logger, store store.EvaluationStore) Evaluator {
	return &evaluator{
		store: store,
		log:   log,
	}
}

// Evaluate implements [Evaluator].
func (e *evaluator) Evaluate(
	ctx context.Context,
	catalogProvider model.Reloader[model.Catalog],
	user model.User,
) []model.EffectiveService {
	var (
		subject          = user.Subject
		userGroups       = slices.Clone(user.Groups)
		catalogSnapshot  = catalogProvider.Current()
		catalogTimestamp = catalogSnapshot.LastUpdate
		l                = e.log.With().Str(xlog.FieldSubject, subject).Logger()
	)

	if stored, err := e.store.Evaluations().Get(ctx, subject); err == nil {
		l.Debug().Int(xlog.FieldServices, len(stored.EffectiveServices)).Msg("cached evaluation found for subject")
		if catalogTimestamp.Equal(stored.CatalogTimestamp) && equalGroups(userGroups, stored.Groups) {
			return slices.Clone(stored.EffectiveServices)
		}
		l.Debug().Msg("cached evaluation is stale, recalculating")
	} else if !errors.Is(err, store.ErrNotFound) {
		l.Warn().Err(err).Msg("failed to load cached evaluation")
	}

	var (
		catalog      = catalogSnapshot.Value
		explanations = evaluateCatalog(catalog, sets.NewFromSlice(userGroups))
		effective    = make([]model.EffectiveService, 0, len(explanations))
	)
	for _, explanation := range explanations {
		if !explanation.Granted {
			continue
		}

		effective = append(effective, model.EffectiveService{
			Service:       explanation.Service,
			EffectiveRole: explanation.EffectiveRole,
		})
	}

	if err := e.store.Evaluations().Set(ctx, subject, model.Evaluation{
		CatalogTimestamp:  catalogTimestamp,
		Groups:            userGroups,
		EffectiveServices: slices.Clone(effective),
	}, evaluationCacheTTL); err != nil {
		l.Warn().Err(err).Msg("failed to cache evaluation")
	}
	l.Debug().Int(xlog.FieldServices, len(effective)).Msg("evaluation completed and cached for subject")

	return slices.Clone(effective)
}

// Explain implements [Evaluator].
func (e *evaluator) Explain(
	_ context.Context,
	catalogProvider model.Reloader[model.Catalog],
	user model.User,
) []model.ServiceExplanation {
	all := evaluateCatalog(catalogProvider.Snapshot(), sets.NewFromSlice(user.Groups))
	explanations := make([]model.ServiceExplanation, 0, len(all))
	for _, explanation := range all {
		if explanation.Granted {
			explanations = append(explanations, explanation)
		}
	}
	return explanations
}

func evaluateCatalog(catalog model.Catalog, groups *sets.Set[string]) []model.ServiceExplanation {
	explanations := make([]model.ServiceExplanation, 0, len(catalog.Services))
	for _, service := range catalog.Services {
		explanations = append(explanations, explainService(groups, service, catalog.GlobalAccess))
	}
	return explanations
}

func explainService(
	groups *sets.Set[string],
	service model.Service,
	globalAccess map[string]model.UserRole,
) model.ServiceExplanation {
	candidates := make([]model.AccessCandidate, 0, len(service.Roles)+len(globalAccess)+1)

	for group, role := range service.Roles {
		candidates = append(candidates, model.AccessCandidate{
			Source:  model.AccessSourceServiceRole,
			Group:   group,
			Role:    role,
			Matched: groups.Contains(group),
		})
	}
	for group, role := range globalAccess {
		candidates = append(candidates, model.AccessCandidate{
			Source:  model.AccessSourceGlobalAccess,
			Group:   group,
			Role:    role,
			Matched: groups.Contains(group),
		})
	}
	if len(service.Roles) == 0 {
		candidates = append(candidates, model.AccessCandidate{
			Source:  model.AccessSourceGeneralAccess,
			Role:    model.UserRoleGeneralAccess,
			Matched: true,
		})
	}

	sortCandidates(candidates)

	explanation := model.ServiceExplanation{
		Service:    service,
		Candidates: candidates,
	}
	for i := range candidates {
		if !candidates[i].Matched {
			continue
		}

		candidates[i].Winner = true
		explanation.Granted = true
		explanation.EffectiveRole = candidates[i].Role
		break
	}
	return explanation
}

var accessSourceOrder = map[model.AccessSource]int{
	model.AccessSourceServiceRole:   0,
	model.AccessSourceGlobalAccess:  1,
	model.AccessSourceGeneralAccess: 2,
}

func sortCandidates(candidates []model.AccessCandidate) {
	roles := make([]model.UserRole, 0, len(candidates))
	for _, candidate := range candidates {
		roles = append(roles, candidate.Role)
	}

	rank := make(map[model.UserRole]int, len(roles))
	for i, role := range model.OrderRoles(roles) {
		rank[role] = i
	}

	slices.SortFunc(candidates, func(a, b model.AccessCandidate) int {
		if diff := cmp.Compare(rank[a.Role], rank[b.Role]); diff != 0 {
			return diff
		}
		if diff := cmp.Compare(accessSourceOrder[a.Source], accessSourceOrder[b.Source]); diff != 0 {
			return diff
		}
		return cmp.Compare(a.Group, b.Group)
	})
}

func equalGroups(current, stored []string) bool {
	return sets.NewFromSlice(current).Equal(sets.NewFromSlice(stored))
}
