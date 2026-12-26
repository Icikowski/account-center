package ui

import (
	"html/template"
	"net/http"
	"slices"
	"sort"

	"github.com/go-chi/chi/v5"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"

	"git.sr.ht/~icikowski/account-center/internal/auth"
	"git.sr.ht/~icikowski/account-center/internal/consts"
	"git.sr.ht/~icikowski/account-center/internal/evaluator"
	"git.sr.ht/~icikowski/account-center/internal/i18n"
	"git.sr.ht/~icikowski/account-center/internal/knowledgebase"
	"git.sr.ht/~icikowski/account-center/internal/model"
	"git.sr.ht/~icikowski/account-center/internal/shared/xhttp"
	"git.sr.ht/~icikowski/account-center/internal/shared/xmiddleware"
	"git.sr.ht/~icikowski/account-center/internal/web/layouts"
	"git.sr.ht/~icikowski/account-center/internal/web/templates"
)

type uiHandler struct {
	bundle *goi18n.Bundle

	instanceName          string
	useGravatar           bool
	showBrowserExtensions bool
	showProfilePage       bool
	catalogSource         model.Reloader[model.Catalog]
	knowledgeBaseSource   model.Reloader[model.KnowledgeBase]
	evaluator             evaluator.Evaluator
}

// NewHandler creates a new web UI handler with the provided instance name, catalog source, and knowledge base source.
func NewHandler(
	instanceName string,
	useGravatar, showBrowserExtensions, showProfilePage bool,
	catalogSource model.Reloader[model.Catalog],
	knowledgeBaseSource model.Reloader[model.KnowledgeBase],
	evaluator evaluator.Evaluator,
) xhttp.RouteBinder {
	return &uiHandler{
		bundle:                i18n.NewBundle(),
		instanceName:          instanceName,
		useGravatar:           useGravatar,
		showBrowserExtensions: showBrowserExtensions,
		showProfilePage:       showProfilePage,
		catalogSource:         catalogSource,
		knowledgeBaseSource:   knowledgeBaseSource,
		evaluator:             evaluator,
	}
}

// Bind implements [xhttp.RouteBinder].
func (h *uiHandler) Bind(r chi.Router) {
	r.Use(
		xmiddleware.I18n(h.bundle),
		xmiddleware.SidebarState,
		h.baseDataMiddleware,
	)

	r.HandleFunc(consts.RouteRoot, h.splash)
	r.HandleFunc(consts.RouteCatalog, h.catalog)
	if h.knowledgeBaseSource != nil {
		r.Route(consts.RouteKnowledgeBaseAttachments, knowledgebase.NewAttachmentsHandler(
			h.knowledgeBaseSource,
			xmiddleware.StaticResourcesCacheControl,
		).Bind)
		r.Route(consts.RouteKnowledgeBase, knowledgebase.NewArticleHandler(
			h.knowledgeBaseSource,
			consts.RouteKnowledgeBase,
			consts.RouteKnowledgeBaseAttachments,
			h.knowledgeBaseListing,
			h.knowledgeBaseArticle,
			knowledgebase.WithNotFoundHandler(h.notFound),
		).Bind)
	} else {
		r.HandleFunc(consts.RouteKnowledgeBase, h.knowledgeBaseDisabled)
	}
	if h.showProfilePage {
		r.HandleFunc(consts.RouteProfile, h.profile)
	}

	r.NotFound(h.notFound)
	r.MethodNotAllowed(h.methodNotAllowed)
}

func (h *uiHandler) splash(w http.ResponseWriter, r *http.Request) {
	session := auth.FromContext(r.Context())
	if session != nil {
		http.Redirect(w, r, consts.RouteCatalog, http.StatusSeeOther)
		return
	}

	renderTemplate(w, r, http.StatusOK, templates.Login())
}

func (h *uiHandler) catalog(w http.ResponseWriter, r *http.Request) {
	session := auth.FromContext(r.Context())
	if session == nil {
		http.Redirect(w, r, consts.RouteLogin, http.StatusSeeOther)
		return
	}

	es := slices.Clone(layouts.FromContext(r.Context()).EffectiveServices)
	sort.SliceStable(es, func(i, j int) bool {
		return es[i].Name < es[j].Name
	})

	renderTemplate(w, r, http.StatusOK, templates.Catalog(es))
}

func (h *uiHandler) knowledgeBaseListing(
	w http.ResponseWriter,
	r *http.Request,
	articles []model.KnowledgeBaseListingArticle,
) {
	renderTemplate(w, r, http.StatusOK, templates.KnowledgeBase(articles))
}

func (h *uiHandler) knowledgeBaseArticle(
	w http.ResponseWriter,
	r *http.Request,
	article model.KnowledgeBaseArticle,
	body template.HTML,
) {
	renderTemplate(w, r, http.StatusOK, templates.KnowledgeBaseArticle(article, body))
}

func (h *uiHandler) knowledgeBaseDisabled(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, r, http.StatusOK, templates.KnowledgeBaseDisabled())
}

func (h *uiHandler) profile(w http.ResponseWriter, r *http.Request) {
	session := auth.FromContext(r.Context())
	if session == nil {
		http.Redirect(w, r, consts.RouteLogin, http.StatusSeeOther)
		return
	}

	user := session.User

	explanations := h.evaluator.Explain(r.Context(), h.catalogSource, user)
	sort.SliceStable(explanations, func(i, j int) bool {
		return explanations[i].Service.Name < explanations[j].Service.Name
	})

	renderTemplate(w, r, http.StatusOK, templates.Profile(user, explanations))
}

func (h *uiHandler) notFound(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, r, http.StatusNotFound, templates.ErrorNotFound())
}

func (h *uiHandler) methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, r, http.StatusMethodNotAllowed, templates.ErrorMethodNotAllowed())
}

func (h *uiHandler) baseDataMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var (
			ctx      = r.Context()
			session  = auth.FromContext(ctx)
			baseData = layouts.BaseData{
				InstanceName: h.instanceName,
				Features: layouts.Features{
					BrowserExtensions: h.showBrowserExtensions,
					ProfilePage:       h.showProfilePage,
				},
			}
		)

		if session != nil {
			baseData.EffectiveServices = h.evaluator.Evaluate(ctx, h.catalogSource, session.User)

			effectiveKnowledgeBaseArticles := 0
			if h.knowledgeBaseSource != nil {
				effectiveKnowledgeBaseArticles = len(h.knowledgeBaseSource.Snapshot().Articles)
			}

			baseData.Counters = layouts.Counters{
				Services:              len(baseData.EffectiveServices),
				KnowledgeBaseArticles: effectiveKnowledgeBaseArticles,
			}
			baseData.User = &layouts.User{
				FullName:    session.User.Name,
				Email:       session.User.Email,
				Picture:     session.User.Picture,
				UseGravatar: h.useGravatar,
			}
		}

		ctx = layouts.NewContext(ctx, baseData)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
