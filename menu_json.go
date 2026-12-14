package adminlte

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

const maxMenuJSON = 1 << 20

// ErrMenuLimit indicates a PHP-shaped menu exceeded the size or nesting limit.
var ErrMenuLimit = errors.New("adminlte: menu exceeds size or depth limit")

// ParseMenu reads a PHP-shaped JSON menu, for example
// ParseMenu([]byte(`["Reports", {"text":"Weekly", "url":"reports/weekly"}]`)).
func ParseMenu(data []byte) (MenuBuilder, error) {
	if len(data) > maxMenuJSON {
		return nil, ErrMenuLimit
	}
	return parseMenu(data, 1, newMenuBudget())
}

type itemJSON struct {
	Key                                     json.RawMessage
	Text, URL, Label, Header, Classes, Icon string
	LabelColor                              string `json:"label_color"`
	Route, Active, Can                      json.RawMessage
	Submenu                                 json.RawMessage
	Data                                    map[string]any
	Model                                   any
	Restricted, Topnav                      bool
	TopnavRight                             bool `json:"topnav_right"`
	TopnavUser                              bool `json:"topnav_user"`
	Type                                    string
	Search                                  bool   `json:"search"`
	SearchMethod                            string `json:"method"`
	SearchInput                             string `json:"input_name"`
	SearchLabel                             string `json:"placeholder"`
}

func parseMenu(raw []byte, depth int, budget *int) (MenuBuilder, error) {
	if depth > MaxMenuDepth {
		return nil, ErrMenuLimit
	}
	var declarations []json.RawMessage
	if err := json.Unmarshal(raw, &declarations); err != nil {
		return nil, err
	}
	if len(declarations) > *budget {
		return nil, ErrMenuLimit
	}
	*budget -= len(declarations)
	menu := make(MenuBuilder, 0, len(declarations))
	for i, declaration := range declarations {
		item, err := parseItem(declaration, depth, budget)
		if err != nil {
			return nil, fmt.Errorf("adminlte: item %d: %w", i, err)
		}
		menu = append(menu, item)
	}
	return menu, nil
}

func parseItem(raw []byte, depth int, budget *int) (MenuItem, error) {
	if len(raw) == 0 {
		return MenuItem{}, errors.New("missing menu item")
	}
	if raw[0] == '"' {
		var label string
		err := json.Unmarshal(raw, &label)
		return MenuItem{Header: true, Text: label}, err
	}
	if raw[0] != '{' {
		return MenuItem{}, errors.New("expected a menu object or header string")
	}
	var source itemJSON
	if err := decodeMenuValue(raw, &source); err != nil {
		return MenuItem{}, err
	}
	item := MenuItem{
		Text: source.Text, URL: source.URL, Badge: source.Label, BadgeColor: source.LabelColor,
		Classes: source.Classes, Data: source.Data, Model: source.Model, Icon: source.Icon,
		Restricted: source.Restricted, Topnav: source.Topnav, TopnavRight: source.TopnavRight, TopnavUser: source.TopnavUser,
	}
	if source.Header != "" {
		item.Header, item.Text = true, source.Header
	}
	if source.Search || source.Type == "navbar-search" || source.Type == "sidebar-custom-search" {
		item.Search = &Search{InputName: source.SearchInput, Method: source.SearchMethod, Placeholder: source.SearchLabel}
		if item.Search.Placeholder == "" {
			item.Search.Placeholder = source.Text
		}
	}
	if defined(source.Key) {
		if source.Key[0] == '"' {
			var key string
			if err := json.Unmarshal(source.Key, &key); err != nil {
				return item, err
			}
			item.Key = key
		} else {
			var key int64
			if err := json.Unmarshal(source.Key, &key); err != nil {
				return item, err
			}
			item.Key = key
		}
	}
	if defined(source.Route) {
		if err := parseRoute(source.Route, &item.Route); err != nil {
			return item, err
		}
	}
	if defined(source.Can) {
		if source.Can[0] == '"' {
			var name string
			if err := json.Unmarshal(source.Can, &name); err != nil {
				return item, err
			}
			if present(name) {
				item.Can = []string{name}
			}
		} else if err := json.Unmarshal(source.Can, &item.Can); err != nil {
			return item, err
		}
	}
	if defined(source.Active) {
		if err := parseActive(source.Active, &item.Active); err != nil {
			return item, err
		}
	}
	if defined(source.Submenu) {
		var err error
		item.Submenu, err = parseMenu(source.Submenu, depth+1, budget)
		if err != nil {
			return item, err
		}
	}
	return item, nil
}

func defined(raw json.RawMessage) bool { return len(raw) != 0 && !bytes.Equal(raw, []byte("null")) }

func decodeMenuValue(raw []byte, value any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return dec.Decode(value)
}

func parseRoute(raw json.RawMessage, route *Route) error {
	if raw[0] == '"' {
		return json.Unmarshal(raw, &route.Name)
	}
	var args []json.RawMessage
	if err := json.Unmarshal(raw, &args); err != nil {
		return err
	}
	if len(args) != 2 {
		return errors.New("expected route name and arguments")
	}
	if err := json.Unmarshal(args[0], &route.Name); err != nil {
		return err
	}
	return decodeMenuValue(args[1], &route.Arguments)
}

func parseActive(raw json.RawMessage, rule *ActiveRule) error {
	switch raw[0] {
	case '"':
		var pattern string
		err := json.Unmarshal(raw, &pattern)
		rule.Patterns = []string{pattern}
		return err
	case '[':
		var patterns []any
		if err := decodeMenuValue(raw, &patterns); err != nil {
			return err
		}
		for _, pattern := range patterns {
			if text, ok := pattern.(string); ok {
				rule.Patterns = append(rule.Patterns, text)
			}
		}
		return nil
	default:
		return json.Unmarshal(raw, &rule.Force)
	}
}
