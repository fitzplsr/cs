package server

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

func NewHandler(root string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", newAPIHandler(root))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if serveStaticApp(w, r) {
			return
		}
		manifest, err := course.Load(root)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		state, err := progress.Load(root)
		if err != nil {
			state = progress.NewState(manifest)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, renderDashboard(manifest, state))
	})
	return mux
}

func renderDashboard(manifest *course.Manifest, state *progress.State) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="ru"><head><meta charset="utf-8"><title>CS Course Dashboard</title>`)
	b.WriteString(`<style>body{font-family:system-ui,sans-serif;margin:32px;line-height:1.45;color:#1f2937}nav a{margin-right:16px}.module{border:1px solid #d1d5db;border-radius:8px;padding:16px;margin:12px 0}.task{margin:6px 0 6px 20px}.status{font-family:monospace;background:#f3f4f6;padding:2px 6px;border-radius:4px}</style>`)
	b.WriteString(`</head><body>`)
	b.WriteString(`<nav><a href="/">Dashboard</a><a href="#modules">Modules</a><a href="#reports">Reports</a></nav>`)
	b.WriteString(`<h1>CS Course Dashboard</h1>`)
	b.WriteString(`<p>Current module: <span class="status">` + html.EscapeString(state.CurrentModule) + `</span></p>`)
	b.WriteString(`<h2 id="modules">Modules</h2>`)
	for _, module := range manifest.Modules {
		moduleState := state.Modules[module.ID]
		b.WriteString(`<section class="module">`)
		b.WriteString(`<h3>` + html.EscapeString(module.ID+" "+module.Title) + ` <span class="status">` + html.EscapeString(moduleState.Status) + `</span></h3>`)
		if len(module.Goals) > 0 {
			b.WriteString(`<strong>Goals</strong><ul>`)
			for _, goal := range module.Goals {
				b.WriteString(`<li>` + html.EscapeString(goal) + `</li>`)
			}
			b.WriteString(`</ul>`)
		}
		b.WriteString(`<strong>Tasks</strong>`)
		for _, task := range module.Tasks {
			taskState := moduleState.Tasks[task.ID]
			b.WriteString(`<div class="task"><span class="status">` + html.EscapeString(taskState.Status) + `</span> ` + html.EscapeString(task.ID+" "+task.Title) + `</div>`)
		}
		b.WriteString(`</section>`)
	}
	b.WriteString(`<h2 id="reports">Reports</h2><p>Weekly reports are saved in <code>progress/weekly-reports/</code>.</p>`)
	b.WriteString(`</body></html>`)
	return b.String()
}
