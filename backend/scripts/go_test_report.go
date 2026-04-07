package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"html/template"
	"os"
	"sort"
	"strings"
)

type testEvent struct {
	Time    string  `json:"Time"`
	Action  string  `json:"Action"`
	Package string  `json:"Package"`
	Test    string  `json:"Test"`
	Elapsed float64 `json:"Elapsed"`
	Output  string  `json:"Output"`
}

type reportRow struct {
	Package string
	Test    string
	Status  string
	Elapsed float64
	Output  string
}

type reportData struct {
	Rows []reportRow
}

func main() {
	input := flag.String("input", "", "input go test json")
	output := flag.String("output", "", "output html file")
	flag.Parse()

	rows, err := parse(*input)
	if err != nil {
		panic(err)
	}
	if err := render(*output, reportData{Rows: rows}); err != nil {
		panic(err)
	}
}

func parse(path string) ([]reportRow, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	rows := map[string]reportRow{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var event testEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			continue
		}
		if event.Test == "" {
			continue
		}
		key := event.Package + "::" + event.Test
		row := rows[key]
		row.Package = event.Package
		row.Test = event.Test
		if event.Elapsed > 0 {
			row.Elapsed = event.Elapsed
		}
		if event.Action == "pass" || event.Action == "fail" || event.Action == "skip" {
			row.Status = event.Action
		}
		if strings.TrimSpace(event.Output) != "" {
			row.Output += event.Output
		}
		rows[key] = row
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	list := make([]reportRow, 0, len(rows))
	for _, row := range rows {
		list = append(list, row)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Package == list[j].Package {
			return list[i].Test < list[j].Test
		}
		return list[i].Package < list[j].Package
	})
	return list, nil
}

func render(path string, data reportData) error {
	const tpl = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <title>Go Test Report</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; margin: 24px; color: #1f2937; }
    h1 { margin-bottom: 16px; }
    table { width: 100%; border-collapse: collapse; }
    th, td { border: 1px solid #d1d5db; padding: 10px; text-align: left; vertical-align: top; }
    th { background: #f3f4f6; }
    .pass { color: #166534; font-weight: 700; }
    .fail { color: #991b1b; font-weight: 700; }
    .skip { color: #92400e; font-weight: 700; }
    pre { white-space: pre-wrap; margin: 0; }
  </style>
</head>
<body>
  <h1>Go Test Report</h1>
  <table>
    <thead>
      <tr>
        <th>Package</th>
        <th>Test</th>
        <th>Status</th>
        <th>Elapsed(s)</th>
        <th>Output</th>
      </tr>
    </thead>
    <tbody>
      {{range .Rows}}
      <tr>
        <td>{{.Package}}</td>
        <td>{{.Test}}</td>
        <td class="{{.Status}}">{{.Status}}</td>
        <td>{{printf "%.3f" .Elapsed}}</td>
        <td><pre>{{.Output}}</pre></td>
      </tr>
      {{end}}
    </tbody>
  </table>
</body>
</html>`

	t, err := template.New("report").Parse(tpl)
	if err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return t.Execute(file, data)
}
