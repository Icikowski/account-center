package layouts

import (
	"slices"

	"github.com/a-h/templ"

	"git.sr.ht/~icikowski/account-center/internal/i18n"
	"git.sr.ht/~icikowski/account-center/internal/model"
	"git.sr.ht/~icikowski/account-center/internal/web/components/icon"
)

// NavigationItem represents a single item in the application's navigation menu.
type NavigationItem struct {
	Key    i18n.Key
	URL    string
	Parent *NavigationItem
}

// FullURL returns the full URL for the navigation item, including the URLs of all parent items.
func (n *NavigationItem) FullURL() string {
	if n.Parent == nil {
		return n.URL
	}
	return n.Parent.FullURL() + n.URL
}

// Breadcrumbs returns the breadcrumb trail for the navigation item, starting from the root item down to the current
// item.
func (n *NavigationItem) Breadcrumbs() []*NavigationItem {
	if n.Parent == nil {
		return []*NavigationItem{n}
	}
	return append(n.Parent.Breadcrumbs(), n)
}

// IsActive checks if the navigation item is active based on the current URL.
//
// Makes sense only on root navigation items, as child items are rendered in form of breadcrumbs.
func (n *NavigationItem) IsActive(currentNav *NavigationItem) bool {
	if currentNav == nil {
		return false
	}
	return slices.Contains(currentNav.Breadcrumbs(), n)
}

type sidebarNavItem struct {
	Item  *NavigationItem
	Icon  func(...icon.Props) templ.Component
	Badge int
}

type sidebarNavGroup struct {
	Key   i18n.Key
	Items []sidebarNavItem
}

// sidebarNavigation returns the sidebar navigation entries for the given base data.
func sidebarNavigation(bd BaseData) []sidebarNavGroup {
	nav := make([]sidebarNavGroup, 1, 2)

	nav[0] = sidebarNavGroup{
		Key: i18n.KeyLabelResources,
		Items: []sidebarNavItem{
			{
				Item:  NavigationCatalog,
				Icon:  icon.LayoutDashboard,
				Badge: bd.Counters.Services,
			},
			{
				Item:  NavigationKnowledgeBase,
				Icon:  icon.NotebookTabs,
				Badge: bd.Counters.KnowledgeBaseArticles,
			},
		},
	}

	if bd.Features.ProfilePage {
		nav = append(nav, sidebarNavGroup{
			Key: i18n.KeyLabelSettings,
			Items: []sidebarNavItem{
				{
					Item: NavigationProfile,
					Icon: icon.CircleUser,
				},
			},
		})
	}

	return nav
}

// Predefined navigation roots that correspond to different sections of the application.
var (
	NavigationCatalog = &NavigationItem{
		Key: i18n.KeySectionCatalog,
		URL: "/catalog",
	}
	NavigationKnowledgeBase = &NavigationItem{
		Key: i18n.KeySectionKnowledgeBase,
		URL: "/kb",
	}
	NavigationProfile = &NavigationItem{
		Key: i18n.KeySectionProfile,
		URL: "/profile",
	}
)

// NavigationKnowledgeBaseArticle creates a navigation item for a specific knowledge
// base article, with the appropriate URL and parent item.
func NavigationKnowledgeBaseArticle(article model.KnowledgeBaseArticle) *NavigationItem {
	return &NavigationItem{
		Key:    i18n.Key(article.Title),
		URL:    "/" + article.Slug,
		Parent: NavigationKnowledgeBase,
	}
}
