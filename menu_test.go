package adminlte

import (
	"errors"
	"strings"
	"testing"
)

func TestActivePatterns(t *testing.T) {
	const current = "https://dashboard.test/reports/weekly?tab=overview#nav"
	for _, tc := range []struct {
		pattern string
		want    bool
	}{
		{"/reports/weekly", true}, {"/reports/*", true}, {"reports/weekly?tab=overview", true},
		{"reports/weekly?tab=files", false}, {"http://dashboard.test/reports/weekly", true},
		{"https://other-dashboard.test/reports/weekly", false},
		{"regex:~^REPORTS/weekly$~i", true}, {"regex:/^reports\\/weekly$/", true},
		{"regex:/[/", false}, {"regex:/(?=reports)/", false}, {"regex:/weekly/g", false},
		{"regex:/", false}, {"regex:/" + strings.Repeat("x", maxPatternBytes) + "/", false},
		{"//dashboard.test/reports/weekly", false}, {"#", false},
	} {
		t.Run(tc.pattern[:min(128, len(tc.pattern))], func(t *testing.T) {
			items := MenuBuilder{{Text: "Report", Active: ActiveRule{Patterns: []string{tc.pattern}}}}
			if got := items.Compile(current, false, Bindings{}).Items()[0].Active; got != tc.want {
				t.Fatalf("active = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMenuFilters(t *testing.T) {
	menu := MenuBuilder{
		{Text: "Denied", Can: []string{"fault", "read"}, URL: "/private"},
		{Text: "Heading", Header: true},
		{Text: "Reports", URL: "reports", Badge: "2", BadgeColor: "info",
			Data: map[string]any{"count": 2, "flag": true, "ignored": []int{}, "bad name": "x"}},
		{Text: "Gone", URL: "gone"},
		{Text: "With filter gate", URL: "filtered"},
	}
	var calls []string
	bindings := Bindings{
		Authorize: func(ability string, _ any) (bool, error) {
			calls = append(calls, ability)
			if ability == "fault" {
				return false, errors.New("unavailable")
			}
			return ability == "read", nil
		},
		Translate: func(text string) string { return strings.ToUpper(text) },
	}
	filter := func(item MenuItem) (MenuItem, bool) {
		switch item.Text {
		case "Reports":
			item.Data["more"] = "value"
			item.Classes = "changed"
		case "With filter gate":
			item.Can = []string{"private"}
		}
		return item, item.Text != "Gone"
	}
	compiled := menu.Compile("/reports", false, bindings, nil, filter)
	items := compiled.Items()
	if len(items) != 2 || !items[0].Header || items[0].Text != "HEADING" || items[0].Href.String() != "" {
		t.Fatalf("unexpected menu: %+v", items)
	}
	link := items[1]
	if link.Text != "REPORTS" || link.Badge != "2" || link.BadgeColor != "info" ||
		link.Class != "changed active" || link.Data["count"] != "2" || link.Data["flag"] != "1" ||
		link.Data["more"] != "value" || len(link.Data) != 3 {
		t.Fatalf("unexpected filtered link: %+v", link)
	}
	if len(calls) != 2 || calls[0] != "fault" || calls[1] != "private" || len(menu[2].Data) != 4 {
		t.Fatalf("gate calls %v, original data %v", calls, menu[2].Data)
	}
	if len((MenuBuilder{{Text: "Restricted", Can: []string{"read"}}}).Compile("/", false, Bindings{}).Items()) != 0 {
		t.Fatal("missing gate must deny")
	}
}

func TestMenuEdits(t *testing.T) {
	menu := MenuBuilder{{Key: "group", Text: "Group", Submenu: []MenuItem{{Key: 7, Text: "First", URL: "/first"}}}}
	if !menu.ContainsKey(int64(7)) || menu.ContainsKey("7") || menu.ContainsKey([]string{"7"}) {
		t.Fatal("unexpected strict key lookup")
	}
	copyOfMenu := menu
	if !menu.Edit(7, After, MenuItem{Key: "second", Text: "Second", URL: "/second"}) {
		t.Fatal("failed to insert nested item")
	}
	if copyOfMenu.ContainsKey("second") {
		t.Fatal("edit mutated shared declarations")
	}
	menu.Add(MenuItem{Key: "third", Text: "Third", URL: "/third"})
	menu.Add(MenuItem{Key: "fourth", Text: "Fourth", URL: "/fourth"})
	items := menu.Compile("/second", false, Bindings{}).Items()
	if len(items) != 3 || items[1].Key != "third" || items[2].Key != "fourth" ||
		items[0].SubmenuClass != "menu-open" || len(items[0].Children) != 2 || !items[0].Children[1].Active {
		t.Fatalf("unexpected append or active state: %+v", items)
	}
	var nilMenu *MenuBuilder
	nilMenu.Add(MenuItem{})
	if nilMenu.Edit("missing", Remove) {
		t.Fatal("nil builder matched")
	}
}

func TestMenuLimits(t *testing.T) {
	const item = `{"text":"Group","submenu":[`
	deep := "[" + strings.Repeat(item, MaxMenuDepth+1) + `{"text":"Leaf","url":"/"}` + strings.Repeat("]}", MaxMenuDepth+1) + "]"
	for _, raw := range []string{deep, strings.Repeat(" ", maxMenuJSON+1),
		"[" + strings.Repeat("\"Heading\",", MaxMenuItems) + "\"Last\"]"} {
		if _, err := ParseMenu([]byte(raw)); !errors.Is(err, ErrMenuLimit) {
			t.Fatalf("expected ErrMenuLimit, got %v", err)
		}
	}
	cycle := MenuBuilder{{Text: "Cycle"}}
	cycle[0].Submenu = cycle
	if cycle.ContainsKey("missing") || len(cycle.Compile("/", false, Bindings{}).Items()) != 0 {
		t.Fatal("cycle escaped bounds")
	}
	wide := make(MenuBuilder, MaxMenuItems+5)
	for i := range wide {
		wide[i] = MenuItem{Text: "Report", URL: "/report"}
	}
	if n := len(wide.Compile("/", false, Bindings{}).Items()); n != MaxMenuItems {
		t.Fatalf("compiled %d items", n)
	}
}

func TestSearch(t *testing.T) {
	menu := MenuBuilder{
		{URL: "/search?q=a&scope=b", Search: &Search{Method: "invalid"}},
		{URL: "/look", Search: &Search{Method: "POST", CSRF: `a"<&`, Placeholder: `Find <reports>`}, TopnavRight: true},
		{URL: "//other.test", Search: &Search{}},
		{URL: "/without-token", Search: &Search{Method: "post"}},
	}
	doc := render(t, "adminlte::page", object{"menu": menu.Compile("/", false, Bindings{}).View()})
	var forms []string
	for n := range doc.Descendants() {
		if n.Data == "form" && attr(n, "role") == "search" {
			forms = append(forms, attr(n, "method")+":"+attr(n, "action"))
		}
	}
	if got := strings.Join(forms, ","); got != "post:/look,get:/search?q=a&scope=b" {
		t.Fatalf("unexpected search forms: %v", forms)
	}
	for n := range doc.Descendants() {
		if n.Data != "input" {
			continue
		}
		switch attr(n, "name") {
		case "_token":
			if attr(n, "value") != `a"<&` {
				t.Fatal("search token was not preserved")
			}
		case "adminlteSearch":
			if attr(n, "type") != "search" {
				t.Fatal("default search field missing")
			}
		}
	}
}

func TestParseSearch(t *testing.T) {
	menu, err := ParseMenu([]byte(`[{"type":"navbar-search","text":"Find","topnav":true,"url":"/q","method":"get","input_name":"q"}]`))
	if err != nil {
		t.Fatal(err)
	}
	compiled := menu.Compile("/", false, Bindings{})
	want := Search{InputName: "q", Method: "get", Placeholder: "Find"}
	if items := compiled.Section("navbar-left"); len(items) != 1 || items[0].Search == nil || *items[0].Search != want {
		t.Fatalf("unexpected search item: %+v", items)
	}
}

func TestActiveRootQuery(t *testing.T) {
	menu := MenuBuilder{{Text: "Root", URL: "https://dashboard.test?tab=overview"}}
	for _, request := range []string{"https://dashboard.test/?tab=overview", "https://dashboard.test?tab=overview"} {
		if !menu.Compile(request, false, Bindings{}).Items()[0].Active {
			t.Fatalf("entry inactive for %s", request)
		}
	}
	if menu.Compile("https://dashboard.test?tab=files", false, Bindings{}).Items()[0].Active {
		t.Fatal("entry active with different query")
	}
}
