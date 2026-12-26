package i18n

import "git.sr.ht/~icikowski/account-center/internal/model"

//go:generate locales/zz_generate.sh

// Key is a type alias for string, representing the key for an internationalized message.
type Key string

// Constants for message keys used in the application.
const (
	KeyLanguageCode Key = "code"

	KeyGeneralAccountCenter            Key = "general.account_center"
	KeyGeneralDescription              Key = "general.description"
	KeyGeneralLanguage                 Key = "general.language"
	KeyGeneralTheme                    Key = "general.theme"
	KeyGeneralSystem                   Key = "general.system"
	KeyGeneralBrowserExtensions        Key = "general.browser_extensions"
	KeyGeneralBrowserExtensionsFirefox Key = "general.browser_extensions.firefox"
	KeyGeneralBrowserExtensionsChrome  Key = "general.browser_extensions.chrome"
	KeyGeneralPreferences              Key = "general.preferences"
	KeyGeneralSession                  Key = "general.session"

	KeyWelcomeMessage Key = "welcome.message"

	KeyAboutVersion      Key = "about.version"
	KeyAboutGitReference Key = "about.git_reference"
	KeyAboutBuildTime    Key = "about.build_time"
	KeyAboutGoVersion    Key = "about.go_version"
	KeyAboutArchitecture Key = "about.architecture"

	KeyAboutLinkProject      Key = "about.link.project"
	KeyAboutLinkRepository   Key = "about.link.repository"
	KeyAboutLinkMirror       Key = "about.link.mirror"
	KeyAboutLinkMailingLists Key = "about.link.mailing_lists"
	KeyAboutLinkIssueTracker Key = "about.link.issue_tracker"

	KeyAuthLogin       Key = "auth.login"
	KeyAuthLogout      Key = "auth.logout"
	KeyAuthRefresh     Key = "auth.refresh"
	KeyAuthUnknownUser Key = "auth.unknown_user"
	KeyAuthNoEmail     Key = "auth.no_email"
	KeyAuthNoSubject   Key = "auth.no_subject"

	KeyLanguageEnglish Key = "language.english"
	KeyLanguagePolish  Key = "language.polish"

	KeyThemeLight Key = "theme.light"
	KeyThemeDark  Key = "theme.dark"

	KeyLabelResources Key = "label.resources"
	KeyLabelSettings  Key = "label.settings"

	KeySectionCatalog       Key = "section.catalog"
	KeySectionKnowledgeBase Key = "section.knowledge_base"
	KeySectionProfile       Key = "section.profile"

	KeyCatalogGoToService       Key = "catalog.go_to_service"
	KeyCatalogNoServices        Key = "catalog.no_services.title"
	KeyCatalogNoServicesMessage Key = "catalog.no_services.description"

	KeyProfileOverview       Key = "profile.overview"
	KeyProfileEvaluations    Key = "profile.evaluations"
	KeyProfileAccountTitle   Key = "profile.account.title"
	KeyProfileAccountSubject Key = "profile.account.subject"

	KeyProfileEvaluationsRole         Key = "profile.evaluations.role"
	KeyProfileEvaluationsEmptyTitle   Key = "profile.evaluations.empty.title"
	KeyProfileEvaluationsEmptyMessage Key = "profile.evaluations.empty.description"
	KeyProfileCandidateWinner         Key = "profile.candidate.winner"
	KeyProfileSourceServiceRole       Key = "profile.source.service_role"
	KeyProfileSourceGlobalAccess      Key = "profile.source.global_access"
	KeyProfileSourceGeneralAccess     Key = "profile.source.general_access"

	KeyKnowledgeBaseGoToArticle       Key = "knowledge_base.go_to_article"
	KeyKnowledgeBaseNoArticles        Key = "knowledge_base.no_articles.title"
	KeyKnowledgeBaseNoArticlesMessage Key = "knowledge_base.no_articles.description"
	KeyKnowledgeBaseDisabled          Key = "knowledge_base.disabled.title"
	KeyKnowledgeBaseDisabledMessage   Key = "knowledge_base.disabled.description"

	KeyErrorGoHome                  Key = "error.go_home"
	KeyErrorNotFound                Key = "error.not_found"
	KeyErrorNotFoundMessage         Key = "error.not_found.description"
	KeyErrorMethodNotAllowed        Key = "error.method_not_allowed"
	KeyErrorMethodNotAllowedMessage Key = "error.method_not_allowed.description"

	KeyRoleSuperuser           Key = "role.superuser"
	KeyRoleSystemAdministrator Key = "role.system_administrator"
	KeyRoleAdministrator       Key = "role.administrator"
	KeyRoleOwner               Key = "role.owner"
	KeyRoleRedactor            Key = "role.redactor"
	KeyRoleEditor              Key = "role.editor"
	KeyRoleContributor         Key = "role.contributor"
	KeyRoleMember              Key = "role.member"
	KeyRoleViewer              Key = "role.viewer"
	KeyRoleUser                Key = "role.user"
	KeyRoleGuest               Key = "role.guest"
	KeyRoleGeneralAccess       Key = "role.general_access"
)

// UserRoleKey return a translation [Key] for a given [model.UserRole].
func UserRoleKey(role model.UserRole) Key {
	return Key("role." + string(role))
}

// AccessSourceKey returns a translation [Key] for a given [model.AccessSource].
func AccessSourceKey(source model.AccessSource) Key {
	return Key("profile.source." + string(source))
}
