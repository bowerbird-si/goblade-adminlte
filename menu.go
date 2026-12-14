package adminlte

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// MaxMenuDepth is the maximum nesting of a PHP menu, including the first level.
const MaxMenuDepth = 16

// MaxMenuItems bounds the number of menu declarations visited per operation.
const MaxMenuItems = 2048

// Route describes PHP's named route and optional arguments.
type Route struct {
	// Name is the application's route identifier.
	Name string
	// Arguments is application-owned route parameter data.
	Arguments any
}

// ActiveRule configures PHP's active filter.
type ActiveRule struct {
	// Force marks an entry active in addition to URL and descendant matches.
	Force bool
	// Patterns contain URL wildcards or regex: expressions.
	Patterns []string
}

// Search configures a search item, analogous to PHP's SearchFilter.
type Search struct {
	// InputName defaults to adminlteSearch.
	InputName string
	// Method accepts get or post and defaults to get.
	Method string
	// CSRF is the application token required for post.
	CSRF string
	// Placeholder is the escaped accessible label and placeholder.
	Placeholder string
}

// MenuItem is one declaration in PHP's menu list.
type MenuItem struct {
	// Key is an optional strict string or integer identifier.
	Key any
	// Text is the label for a regular item.
	Text string
	// Header marks a sidebar heading. Text is used as the label.
	Header bool
	// Badge is optional secondary label text.
	Badge string
	// BadgeColor is an allowlisted Bootstrap badge color, defaulting to secondary.
	BadgeColor string
	// URL takes priority over Route when present.
	URL string
	// Route is the optional named route.
	Route Route
	// Can lists abilities, any of which may authorize the entry.
	Can []string
	// Model passes application-owned subjects to the authorization callback.
	Model any
	// Restricted hides this item and its descendants.
	Restricted bool
	// Active provides explicit active rules.
	Active ActiveRule
	// Submenu is a nested list. An empty non-nil list is a hidden group.
	Submenu []MenuItem
	// Classes supplies extra escaped link classes.
	Classes string
	// Data supplies scalar data attributes. Keys may contain ASCII letters, digits, hyphens and underscores.
	Data map[string]any
	// Icon is an application icon name.
	Icon string
	// Topnav places the item in the left navbar.
	Topnav bool
	// TopnavRight places the item in the right navbar.
	TopnavRight bool
	// TopnavUser places the item in the navbar's user region.
	TopnavUser bool
	// Search makes the entry a search form.
	Search *Search
}

// Bindings are the request-local equivalents of PHP's URL, route, gate and translation services.
// The zero value uses rooted links and hides entries requiring authorization.
type Bindings struct {
	// URL resolves an application-relative URL. The final result is validated.
	URL func(value string) string
	// Route resolves a named route. An empty result falls back to "#".
	Route func(route Route) string
	// Authorize checks one ability. An error hides the item.
	Authorize func(ability string, model any) (bool, error)
	// Translate resolves plain-text menu strings.
	Translate func(value string) string
	// Icon resolves app-owned SVG markup. A nil callback omits icons.
	Icon IconRenderer
}

func (b Bindings) url(raw string) string {
	if b.URL != nil {
		return b.URL(raw)
	}
	if strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "#") || strings.ContainsRune(raw, ':') {
		return raw
	}
	return "/" + raw
}

func (b Bindings) text(s string) string {
	if b.Translate != nil {
		return b.Translate(s)
	}
	return s
}

func (b Bindings) allowed(item MenuItem) bool {
	if item.Restricted {
		return false
	}
	if len(item.Can) == 0 {
		return true
	}
	if b.Authorize == nil {
		return false
	}
	for _, ability := range item.Can {
		if !present(ability) {
			continue
		}
		ok, err := b.Authorize(ability, item.Model)
		if err != nil || ok {
			return err == nil && ok
		}
	}
	return false
}

// Filter transforms an authorized menu declaration before the standard filters.
// Return false to remove it. The original gate also applies to the transformed declaration.
type Filter func(MenuItem) (MenuItem, bool)

// MenuEdit names an operation on PHP's keyed menu builder.
type MenuEdit uint8

const (
	// Before inserts before the first matching item.
	Before MenuEdit = iota
	// After inserts after the first matching item.
	After
	// Inside appends children to the first matching item.
	Inside
	// Remove removes the first matching item.
	Remove
)

// MenuBuilder is PHP's ordered menu builder. Build it with a slice literal or ParseMenu.
// Configure before serving, then share read-only across requests.
type MenuBuilder []MenuItem

// Add appends items as PHP's Builder::add does.
func (m *MenuBuilder) Add(items ...MenuItem) {
	if m != nil {
		*m = append(slices.Clone(*m), items...)
	}
}

// ContainsKey looks up a strict string or integer key in depth-first order.
func (m MenuBuilder) ContainsKey(key any) bool {
	_, found := editMenu(m, key, Before, nil, 1, newMenuBudget())
	return found
}

// Edit applies a PHP addBefore, addAfter, addIn or remove operation.
func (m *MenuBuilder) Edit(key any, operation MenuEdit, items ...MenuItem) bool {
	if m == nil || operation > Remove {
		return false
	}
	result, found := editMenu(*m, key, operation, items, 1, newMenuBudget())
	if found {
		*m = result
	}
	return found
}

func newMenuBudget() *int {
	budget := MaxMenuItems
	return &budget
}

func editMenu(items []MenuItem, key any, operation MenuEdit, additions []MenuItem, depth int, budget *int) ([]MenuItem, bool) {
	if depth > MaxMenuDepth {
		return items, false
	}
	for i, item := range items {
		if *budget == 0 {
			break
		}
		*budget--
		if !sameKey(item.Key, key) {
			children, found := editMenu(item.Submenu, key, operation, additions, depth+1, budget)
			if !found {
				continue
			}
			items = slices.Clone(items)
			items[i].Submenu = children
			return items, true
		}
		switch operation {
		case Before:
			return slices.Insert(slices.Clone(items), i, additions...), true
		case After:
			return slices.Insert(slices.Clone(items), i+1, additions...), true
		case Inside:
			items = slices.Clone(items)
			items[i].Submenu = slices.Concat(item.Submenu, additions)
			return items, true
		case Remove:
			return slices.Delete(slices.Clone(items), i, i+1), true
		}
	}
	return items, false
}

func sameKey(a, b any) bool {
	switch a := a.(type) {
	case string:
		b, ok := b.(string)
		return ok && a == b
	case int:
		return sameKey(int64(a), b)
	case int64:
		switch b := b.(type) {
		case int:
			return a == int64(b)
		case int64:
			return a == b
		}
	}
	return false
}

// Menu contains resolved entries for a single request.
type Menu struct {
	items  []Entry
	topnav bool
}

// Entry is the resolved PHP menu item passed to Blade.
type Entry struct {
	// Key is the declaration's identifier.
	Key any
	// Text is translated link or heading text.
	Text string
	// Header indicates a heading.
	Header bool
	// Badge is translated badge text.
	Badge string
	// BadgeColor is the resolved Bootstrap badge color.
	BadgeColor string
	// Href is the validated link URL.
	Href SafeURL
	// Active indicates an active link or group.
	Active bool
	// Class includes the configured classes and active state.
	Class string
	// SubmenuClass is menu-open for an active sidebar group.
	SubmenuClass string
	// Children contains visible nested entries.
	Children []Entry
	// Data is the filtered scalar attribute map.
	Data map[string]string
	// Icon is the requested icon name.
	Icon string
	// Search holds the resolved form inputs for a search item.
	Search *Search

	iconRenderer                    IconRenderer
	sidebar, nav, left, right, user bool
}

// IconHTML resolves the entry's decorative icon through the application registry.
func (e Entry) IconHTML() (string, error) {
	if e.Icon == "" || e.iconRenderer == nil {
		return "", nil
	}
	return e.iconRenderer(e.Icon)
}

// Items returns the compiled entries in PHP's menu order.
// Treat the returned slice and its contents as read-only.
func (m Menu) Items() []Entry { return m.items }

// Section selects PHP's sidebar, navbar-left, navbar-right or navbar-user
// region. An unknown region returns the entire menu.
func (m Menu) Section(name string) []Entry {
	var result []Entry
	for _, entry := range m.items {
		visible := true
		switch name {
		case "sidebar":
			visible = entry.sidebar
		case "navbar-left":
			visible = entry.nav && (entry.left || (m.topnav && entry.sidebar))
		case "navbar-right":
			visible = entry.nav && entry.right
		case "navbar-user":
			visible = entry.nav && entry.user
		}
		if visible {
			result = append(result, entry)
		}
	}
	return result
}

// View returns the four PHP sections indexed by the keys the built-in views use.
func (m Menu) View() map[string]any {
	return map[string]any{"sidebar": m.Section("sidebar"), "navbar_left": m.Section("navbar-left"),
		"navbar_right": m.Section("navbar-right"), "navbar_user": m.Section("navbar-user")}
}

// Compile builds request-local PHP menu data. Configure bindings and filters once
// or create them per request. A cyclic or oversized tree is truncated.
func (m MenuBuilder) Compile(currentURL string, topnav bool, bindings Bindings, filters ...Filter) Menu {
	c := menuCompiler{newRequestURL(currentURL), bindings, filters, MaxMenuItems}
	return Menu{items: c.compile(m, 1), topnav: topnav}
}

type menuCompiler struct {
	request   requestURL
	bindings  Bindings
	filters   []Filter
	remaining int
}

func (c *menuCompiler) compile(items []MenuItem, depth int) []Entry {
	if depth > MaxMenuDepth {
		return nil
	}
	var result []Entry
	for _, item := range items {
		if c.remaining == 0 {
			break
		}
		c.remaining--
		if !c.bindings.allowed(item) {
			continue
		}
		if len(c.filters) != 0 {
			var ok bool
			item, ok = c.filter(item)
			if !ok {
				continue
			}
		}
		if entry, ok := c.entry(item, depth); ok {
			result = append(result, entry)
		}
	}
	return result
}

func (c *menuCompiler) filter(item MenuItem) (MenuItem, bool) {
	// Isolate each declaration's immediate containers. A filter may replace nested
	// declarations or model arguments, which it must treat as read-only.
	item.Data = maps.Clone(item.Data)
	item.Can = slices.Clone(item.Can)
	item.Submenu = slices.Clone(item.Submenu)
	item.Active.Patterns = slices.Clone(item.Active.Patterns)
	if item.Search != nil {
		search := *item.Search
		item.Search = &search
	}
	original := item
	for _, filter := range c.filters {
		if filter != nil {
			var keep bool
			item, keep = filter(item)
			if !keep {
				return item, false
			}
		}
	}
	if item.Restricted || len(item.Can) != 0 || len(original.Can) != 0 {
		return item, c.bindings.allowed(item)
	}
	return item, true
}

func (c *menuCompiler) entry(item MenuItem, depth int) (Entry, bool) {
	group := item.Submenu != nil
	children := c.compile(item.Submenu, depth+1)
	if (group && len(children) == 0) || (item.Header && !present(item.Text)) {
		return Entry{}, false
	}
	href := c.href(item)
	search := resolveSearch(item.Search, href)
	if item.Search != nil && search == nil {
		return Entry{}, false
	}
	nav := group || (item.Text != "" && (item.URL != "" || item.Route.Name != "")) || search != nil
	sidebar := (nav || item.Header) && !(item.Topnav || item.TopnavRight || item.TopnavUser)
	match := func(pattern string) bool { return c.request.matches(pattern, c.bindings) }
	active := !item.Header && (item.Active.Force ||
		slices.ContainsFunc(item.Active.Patterns, match) ||
		slices.ContainsFunc(children, func(child Entry) bool { return child.Active }) ||
		c.request.matchesResolved(href.raw) || (present(item.URL) && match(item.URL)))
	class := joinClass("", item.Classes)
	var submenuClass string
	if active {
		class = joinClass(class, "active")
		if sidebar && group {
			submenuClass = "menu-open"
		}
	}
	badge := ""
	if item.Badge != "" {
		badge = c.bindings.text(item.Badge)
	}
	return Entry{
		Key: item.Key, Text: c.bindings.text(item.Text), Header: item.Header,
		Badge: badge, BadgeColor: badgeColor(item.BadgeColor),
		Href: href, Active: active, Class: class, SubmenuClass: submenuClass,
		Children: children, Data: dataAttributes(item.Data), Icon: item.Icon,
		Search: search, iconRenderer: c.bindings.Icon, nav: nav, sidebar: sidebar,
		left: item.Topnav, right: item.TopnavRight, user: item.TopnavUser,
	}, true
}

func (c *menuCompiler) href(item MenuItem) SafeURL {
	if item.Header {
		return SafeURL{}
	}
	raw := "#"
	switch {
	case present(item.URL):
		raw = c.bindings.url(item.URL)
	case item.Route.Name != "" && c.bindings.Route != nil:
		raw = c.bindings.Route(item.Route)
	}
	if safe, err := ParseURL(raw); err == nil {
		return safe
	}
	return SafeURL{"#"}
}

func resolveSearch(input *Search, href SafeURL) *Search {
	if input == nil || !rootedAction(href.raw) {
		return nil
	}
	search := *input
	if !present(search.InputName) {
		search.InputName = "adminlteSearch"
	}
	if strings.EqualFold(search.Method, "post") {
		if strings.TrimSpace(search.CSRF) == "" {
			return nil
		}
		search.Method = "post"
	} else {
		search.Method = "get"
	}
	search.Placeholder = cmp.Or(search.Placeholder, "Search")
	return &search
}

func badgeColor(color string) string {
	switch color {
	case "primary", "secondary", "success", "danger", "warning", "info", "light", "dark":
		return color
	default:
		return "secondary"
	}
}

func dataAttributes(data map[string]any) map[string]string {
	if len(data) == 0 {
		return nil
	}
	result := make(map[string]string, len(data))
	for k, value := range data {
		if !validDataKey(k) {
			continue
		}
		switch v := value.(type) {
		case nil:
			result[k] = ""
		case string:
			result[k] = v
		case bool:
			result[k] = ""
			if v {
				result[k] = "1"
			}
		case json.Number:
			result[k] = v.String()
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
			result[k] = fmt.Sprint(v)
		}
	}
	return result
}

func validDataKey(key string) bool {
	return key != "" && strings.IndexFunc(key, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' || c == '-' || c == '_')
	}) == -1
}
