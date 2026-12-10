package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"dibiex/internal/database"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/jackc/pgx/v5/pgtype"
)

type resultCellView struct {
	column, raw, jsonText string
	nodes                 []database.Property
	showJSON              bool
	expanded              map[string]bool
	code                  editor.State
	window                *mygo.Window
	feedback              string
	copyText              func(string)
}

// Keep inline painting bounded. The result row and raw viewer retain the loaded text.
func resultTextPreview(value string) string {
	const maxPreviewBytes = 1024
	if len(value) <= maxPreviewBytes {
		return value
	}
	return strings.ToValidUTF8(value[:maxPreviewBytes], "") + "…"
}

func (a *App) openResultCell(column, raw string, kind string, fields []database.ResultField) {
	if current := a.resultCell; current != nil && current.window != nil {
		current.window.Focus()
		return
	}
	nodes := structuredCellNodes(a.client.Settings().IsAdobeQueryService(), column, raw, kind, fields)
	f := &resultCellView{
		column: column, raw: raw, nodes: nodes, showJSON: nodes == nil,
		expanded: map[string]bool{}, jsonText: formattedCellJSON(raw, nodes),
		copyText: mygo.Clipboard.WriteText,
	}
	if fields != nil && len(nodes) == 1 {
		f.jsonText = formattedPropertyJSON(nodes[0])
	}
	code, label := f.jsonText, "JSON value"
	if code == "" {
		code, label = raw, "Raw value"
	}
	f.code = editor.State{
		Buffer: editor.NewBuffer(code), ReadOnly: true, SoftWrap: true,
		Font: ui.Font{Family: "JetBrains Mono", Size: 12}, Label: label,
	}
	if f.jsonText != "" {
		f.code.Buffer.SetLanguage(editor.LanguageFor("value.json"))
	}
	a.resultCell = f
	if a.win == nil {
		return
	}
	f.window = newModalWindow(mygo.WindowOptions{
		Title: "Nested value", Width: 740, Height: 620, MinWidth: 500, MinHeight: 380, Parent: a.win,
	}, func(c *ui.Context) {
		if c.Shortcut(0, ui.KeyEscape) {
			a.closeResultCell()
			return
		}
		f.view(c, paletteOf(c), a.closeResultCell)
	})
	f.window.OnClosed(func() {
		f.window = nil
		if a.resultCell == f {
			a.resultCell = nil
		}
	})
}

func (a *App) closeResultCell() {
	if a.resultCell != nil && a.resultCell.window != nil {
		a.resultCell.window.Close()
		return
	}
	a.resultCell = nil
}

func formattedCellJSON(raw string, nodes []database.Property) string {
	if len(nodes) == 1 && nodes[0].Value == "Map" {
		return formattedPropertyJSON(nodes[0])
	}
	raw = strings.TrimSpace(raw)
	// A structured cell without a parsed tree may have exceeded the depth or
	// node limits. Avoid expanding its indentation in memory.
	if len(nodes) == 0 && (strings.HasPrefix(raw, "{") || strings.HasPrefix(raw, "[")) {
		return ""
	}
	var formatted bytes.Buffer
	if json.Indent(&formatted, []byte(raw), "", "  ") == nil {
		return formatted.String()
	}
	return ""
}

func formattedPropertyJSON(node database.Property) string {
	var raw, formatted bytes.Buffer
	writePropertyJSON(&raw, node)
	if json.Indent(&formatted, raw.Bytes(), "", "  ") != nil {
		return ""
	}
	return formatted.String()
}

func writePropertyJSON(out *bytes.Buffer, node database.Property) {
	switch node.Value {
	case "Object", "Map", "Record", "Array":
		array := node.Value == "Array"
		if array {
			out.WriteByte('[')
		} else {
			out.WriteByte('{')
		}
		for i, child := range node.Children {
			if i > 0 {
				out.WriteByte(',')
			}
			if !array {
				key, _ := json.Marshal(child.Name)
				out.Write(key)
				out.WriteByte(':')
			}
			writePropertyJSON(out, child)
		}
		if array {
			out.WriteByte(']')
		} else {
			out.WriteByte('}')
		}
	default:
		if value, err := strconv.Unquote(node.Value); err == nil {
			encoded, _ := json.Marshal(value)
			out.Write(encoded)
		} else {
			out.WriteString(node.Value)
		}
	}
}

func resultFieldCopyText(node database.Property) string {
	if value, err := strconv.Unquote(node.Value); err == nil {
		return value
	}
	switch node.Value {
	case "Object", "Map", "Record", "Array":
		return formattedPropertyJSON(node)
	default:
		return node.Value
	}
}

func structuredCellNodes(adobe bool, column, raw, kind string, fields []database.ResultField) []database.Property {
	var nodes []database.Property
	if adobe && strings.EqualFold(column, "identityMap") {
		nodes = adobeIdentityMapTree(raw)
	}
	if nodes == nil {
		nodes = jsonCellTree(raw)
		if len(nodes) == 1 && fields != nil {
			nameResultRecord(&nodes[0], fields, strings.HasSuffix(kind, "[]"))
		}
	}
	return nodes
}

func nameResultRecord(node *database.Property, fields []database.ResultField, repeated bool) {
	if node.Value != "Array" {
		return
	}
	if repeated {
		for i := range node.Children {
			nameResultRecord(&node.Children[i], fields, false)
		}
		return
	}
	if len(node.Children) != len(fields) {
		return
	}
	node.Value = "Record"
	for i, field := range fields {
		child := &node.Children[i]
		child.Name = field.Name
		if field.Fields != nil {
			nameResultRecord(child, field.Fields, strings.HasSuffix(field.Type, "[]"))
		}
	}
}

// Walk JSON tokens so keys stay in source order and numeric IDs never round through float64.
func jsonCellTree(raw string) []database.Property {
	raw = strings.TrimSpace(raw)
	if raw == "" || (raw[0] != '{' && raw[0] != '[') {
		return nil
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	budget := 4096
	root, err := readJSONCellNode(decoder, "Value", 0, &budget)
	if err != nil {
		return nil
	}
	if _, err = decoder.Token(); err != io.EOF {
		return nil
	}
	return []database.Property{root}
}

func readJSONCellNode(d *json.Decoder, name string, depth int, budget *int) (database.Property, error) {
	node := database.Property{Name: name}
	*budget--
	if depth > 24 || *budget < 0 {
		return node, fmt.Errorf("nested value exceeds the display limit")
	}
	token, err := d.Token()
	if err != nil {
		return node, err
	}
	switch value := token.(type) {
	case json.Delim:
		node.Value = "Array"
		if value == '{' {
			node.Value = "Object"
		}
		for i := 0; d.More(); i++ {
			label := fmt.Sprintf("[%d]", i)
			if value == '{' {
				key, err := d.Token()
				if err != nil {
					return node, err
				}
				var ok bool
				label, ok = key.(string)
				if !ok {
					return node, fmt.Errorf("invalid JSON object key")
				}
			}
			child, err := readJSONCellNode(d, label, depth+1, budget)
			if err != nil {
				return node, err
			}
			node.Children = append(node.Children, child)
		}
		_, err = d.Token()
	case string:
		node.Value = strconv.Quote(value)
	case nil:
		node.Value = "null"
	default:
		node.Value = fmt.Sprint(value)
	}
	return node, err
}

var adobeIdentityNamespace = regexp.MustCompile(`^([a-zA-Z0-9_.-]+)\s*->\s*("(?:[^"\\]|\\["\\])*")`)
var adobeIdentityRecord = regexp.MustCompile(`^\((ambiguous|authenticated|loggedOut),("(?:[^"\\]|\\["\\]|"")*"|[^,()"\\]+),([tf])\)`)

// Query Service displays the XDM map as namespace-to-array text, with composite records inside braces.
func adobeIdentityMapTree(raw string) []database.Property {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "[") || !strings.HasSuffix(raw, "]") {
		return nil
	}
	entries := strings.TrimSpace(raw[1 : len(raw)-1])
	root := database.Property{Name: "Value", Value: "Map"}
	for entries != "" {
		match := adobeIdentityNamespace.FindStringSubmatch(entries)
		if match == nil {
			return nil
		}
		array, err := strconv.Unquote(match[2])
		if err != nil || !strings.HasPrefix(array, "{") || !strings.HasSuffix(array, "}") {
			return nil
		}
		namespace := database.Property{Name: match[1], Value: "Array"}
		records := strings.TrimSpace(array[1 : len(array)-1])
		for i := 0; records != ""; i++ {
			record := adobeIdentityRecord.FindString(records)
			if record == "" {
				return nil
			}
			scan := pgtype.NewCompositeTextScanner(nil, []byte(record))
			var fields [3]string
			for j := range fields {
				if !scan.Next() {
					return nil
				}
				fields[j] = string(scan.Bytes())
			}
			if scan.Next() || scan.Err() != nil {
				return nil
			}
			namespace.Children = append(namespace.Children, database.Property{
				Name: fmt.Sprintf("[%d]", i), Value: "Record",
				Children: []database.Property{
					{Name: "authenticatedState", Value: strconv.Quote(fields[0])},
					{Name: "id", Value: strconv.Quote(fields[1])},
					{Name: "primary", Value: strconv.FormatBool(fields[2] == "t")},
				},
			})
			records, err = nextAdobeIdentityItem(records[len(record):])
			if err != nil {
				return nil
			}
		}
		root.Children = append(root.Children, namespace)
		entries, err = nextAdobeIdentityItem(entries[len(match[0]):])
		if err != nil {
			return nil
		}
	}
	return []database.Property{root}
}

func nextAdobeIdentityItem(rest string) (string, error) {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return "", nil
	}
	if next, ok := strings.CutPrefix(rest, ","); ok && strings.TrimSpace(next) != "" {
		return strings.TrimSpace(next), nil
	}
	return "", fmt.Errorf("invalid nested value separator")
}

func (a *App) resultCellDialog(c *ui.Context, k palette) {
	f := a.resultCell
	if f == nil || a.win != nil {
		return
	}
	width, height := c.Size()
	open := true
	ui.DialogBase(c.Key("result-cell-viewer"), &open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, .4))
		panel.Width(min(float32(740), width-32)).Height(min(float32(560), height-40)).
			Radius(10).Clip().Background(k.panel).Border(1, k.border).Label("Nested value dialog").
			Children(func() { f.view(c, k, func() { open = false }) })
	})
	if !open {
		a.closeResultCell()
	}
}

func (f *resultCellView) view(c *ui.Context, k palette, close func()) {
	ui.Column(c).Fill().Padding(16).Gap(10).Background(k.panel).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, f.column).SingleLine().MinWidth(0).Grow(1).FontSize(16).FontWeight(600).TextColor(k.text).Tooltip(f.column)
			if f.nodes != nil && f.jsonText != "" {
				label := "Show JSON"
				if f.showJSON {
					label = "Show tree"
				}
				if ui.Button(c, label).Clicked() {
					f.showJSON = !f.showJSON
					f.feedback = ""
				}
			}
		})
		if f.showJSON {
			if f.jsonText == "" {
				ui.Text(c, "Tree view is unavailable for this value.").FontSize(11).TextColor(k.muted)
			}
			f.code.Theme = editor.DefaultTheme(c.Theme())
			f.code.Theme.Background = k.editor
			f.code.Theme.Selection = k.selected
			editor.View(c.Key("result-cell-code"), &f.code).FillWidth().Grow(1).MinHeight(0).MinWidth(0).Border(1, k.border).Radius(6)
		} else {
			ui.Scroll(c).Grow(1).FillWidth().MinHeight(0).Border(1, k.border).Radius(6).Background(k.editor).Children(func() {
				ui.Column(c).FillWidth().MinWidth(0).Padding(8).Children(func() {
					expandableValueTree(c, k, f.nodes, f.expanded, "", 0, func(node database.Property) {
						f.copyText(resultFieldCopyText(node))
						f.feedback = "Copied " + resultFieldLabel(node.Name)
					})
				})
			})
		}
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			message := f.feedback
			if message == "" && !f.showJSON {
				message = "Click a field to copy its value."
			}
			ui.Text(c, message).SingleLine().Grow(1).MinWidth(0).FontSize(11).TextColor(k.muted)
			copyLabel, copyText := "Copy raw value", f.raw
			if f.showJSON && f.jsonText != "" {
				copyLabel, copyText = "Copy JSON", f.jsonText
			}
			if ui.Button(c, copyLabel).Clicked() {
				f.copyText(copyText)
				f.feedback = "Copied to clipboard"
			}
			if ui.Button(c, "Close").Clicked() {
				close()
			}
		})
	})
}

func resultFieldLabel(name string) string {
	if name == "" {
		return `""`
	}
	return resultTextPreview(name)
}

func expandableValueTree(c *ui.Context, k palette, nodes []database.Property, expanded map[string]bool, parent string, depth int, copyValue func(database.Property)) {
	for i, node := range nodes {
		path := parent + "/" + strconv.Itoa(i)
		open := depth == 0
		if value, ok := expanded[path]; ok {
			open = value
		}
		row := ui.Row(c.Key(path)).FillWidth().MinWidth(0).Height(26).Padding(0, 2, 0, float32(min(depth*14, 100))).Gap(6).AlignItems(ui.Center)
		row.Children(func() {
			if len(node.Children) != 0 {
				label := "Expand " + node.Name
				if open {
					label = "Collapse " + node.Name
				}
				if treeChevron(c, k, open, label).Clicked() {
					open = !open
					expanded[path] = open
				}
			} else {
				ui.Box(c).Width(12).Shrink(0)
			}
			fields := func() {
				name, value := resultFieldLabel(node.Name), resultTextPreview(node.Value)
				ui.Text(c, name).SingleLine().MaxWidth(220).MinWidth(0).TextColor(k.text).Tooltip(name)
				text := ui.Text(c, value).SingleLine().Grow(1).MinWidth(0).Font("JetBrains Mono").FontSize(11).TextColor(k.muted)
				if copyValue == nil {
					text.Tooltip(value)
				}
			}
			if copyValue == nil {
				fields()
				return
			}
			label := "Copy " + resultFieldLabel(node.Name) + " value"
			button := ui.ButtonBase(c.Key("copy-field")).Grow(1).FillHeight().MinWidth(0).Padding(0, 4).Gap(8).
				AlignItems(ui.Center).Radius(4).Cursor(ui.CursorPointer).Label(label).Tooltip(label)
			highlight := button.Hovered() || button.Focused()
			if highlight {
				button.Background(k.header)
			}
			button.Children(func() {
				fields()
				if highlight {
					ui.Icon(c, controlIcon("copy")).Size(12, 12).Shrink(0).TextColor(k.muted)
				} else {
					ui.Box(c).Width(12).Shrink(0)
				}
			})
			if button.Clicked() {
				copyValue(node)
			}
		})
		if open && len(node.Children) != 0 {
			expandableValueTree(c, k, node.Children, expanded, path, depth+1, copyValue)
		}
	}
}
