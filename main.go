package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/creack/pty"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	username := os.Getenv("USER")
	if username == "" {
		log.Fatal("USER environment variable is required")
	}

	fs := NewFileSystem(username)
	tmpl := template.Must(template.ParseGlob("templates/*.html"))

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/~", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/~/", handleIDE(tmpl, fs))
	mux.HandleFunc("/~", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/~" {
			http.Redirect(w, r, "/~/", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/api/fs/list", handleFSList(fs))
	mux.HandleFunc("/api/fs/tree", handleFSTree(fs))
	mux.HandleFunc("/api/fs/mkdir", handleFSMkdir(fs))
	mux.HandleFunc("/api/fs/delete", handleFSDelete(fs))
	mux.HandleFunc("/api/fs/rename", handleFSRename(fs))
	mux.HandleFunc("/api/files/read", handleFileRead(fs))
	mux.HandleFunc("/api/files/write", handleFileWrite(fs))
	mux.HandleFunc("/api/search", handleSearch(fs))
	mux.HandleFunc("/api/terminal/ws", handleTerminal(username))
	mux.HandleFunc("/api/git/status", handleGitStatus(fs))
	mux.HandleFunc("/api/git/log", handleGitLog(fs))
	mux.HandleFunc("/api/git/diff", handleGitDiff(fs))
	mux.HandleFunc("/api/git/commit", handleGitCommit(fs))
	mux.HandleFunc("/api/git/branch", handleGitBranch(fs))

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	log.Printf("WebTerm starting on %s for user %s", addr, username)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func handleIDE(tmpl *template.Template, fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		relPath := strings.TrimPrefix(r.URL.Path, "/~")
		if relPath == "" || relPath == "/" {
			relPath = "/"
		}

		data := struct {
			RootPath    string
			CurrentPath string
			Username    string
		}{
			RootPath:    relPath,
			CurrentPath: relPath,
			Username:    filepath.Base(fs.Root()),
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func handleFSList(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get("path")
		if path == "" {
			path = "/"
		}

		entries, err := fs.ListDir(path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	}
}

func handleFSTree(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get("path")
		if path == "" {
			path = "/"
		}

		entries, err := fs.ListDir(path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		tmpl, err := template.New("tree-items").Parse(treeItemsTemplate)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, entries)
	}
}

const treeItemsTemplate = `
{{range .}}
<div class="tree-item" data-path="{{.Path}}" data-is-dir="{{.IsDir}}">
  <div class="tree-item-row" onclick="treeItemClick(this)" data-path="{{.Path}}" data-is-dir="{{.IsDir}}" style="padding: 3px 8px; font-size: 13px; border-radius: 5px;">
    {{if .IsDir}}
    <span class="tree-chevron" data-lucide="chevron-right" style="width:14px;height:14px;"></span>
    <span class="tree-icon" data-lucide="folder" style="width:16px;height:16px;"></span>
    {{else}}
    <span class="tree-chevron" style="width:14px"></span>
    <span class="tree-icon file-icon" data-lucide="file-text" data-ext="{{.Name}}" style="width:16px;height:16px;"></span>
    {{end}}
    <span class="tree-name truncate">{{.Name}}</span>
  </div>
  {{if .IsDir}}
  <div class="tree-children" data-path="{{.Path}}"></div>
  {{end}}
</div>
{{end}}
`

func handleFSMkdir(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		path := r.FormValue("path")
		if path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}

		if err := fs.CreateDir(path); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleFSDelete(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		path := r.FormValue("path")
		if path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}

		if err := fs.Delete(path); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleFSRename(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		oldPath := r.FormValue("old_path")
		newPath := r.FormValue("new_path")
		if oldPath == "" || newPath == "" {
			http.Error(w, "old_path and new_path are required", http.StatusBadRequest)
			return
		}

		if err := fs.Rename(oldPath, newPath); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleFileRead(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get("path")
		if path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}

		content, err := fs.ReadFile(path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"path":    path,
			"content": content,
		})
	}
}

func handleFileWrite(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		path := r.FormValue("path")
		content := r.FormValue("content")
		if path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}

		if err := fs.WriteFile(path, content); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

type SearchResult struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Text string `json:"text"`
	Path string `json:"path"`
}

func handleSearch(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		searchPath := r.URL.Query().Get("path")
		if searchPath == "" {
			searchPath = "/"
		}
		searchType := r.URL.Query().Get("type")
		if searchType == "" {
			searchType = "content"
		}

		if query == "" {
			http.Error(w, "query is required", http.StatusBadRequest)
			return
		}

		var results []SearchResult

		if searchType == "filename" {
			results = searchByFilename(fs, query, searchPath)
		} else {
			results = searchByContent(fs, query, searchPath)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}

func searchByFilename(fs *FileSystem, query, searchPath string) []SearchResult {
	var results []SearchResult
	abs, err := fs.resolvePath(searchPath)
	if err != nil {
		return results
	}

	pattern := strings.ToLower(query)
	filepath.WalkDir(abs, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		if strings.Contains(strings.ToLower(d.Name()), pattern) {
			rel, _ := filepath.Rel(fs.root, path)
			results = append(results, SearchResult{
				File: d.Name(),
				Path: "/" + rel,
				Text: d.Name(),
			})
		}
		return nil
	})

	return results
}

func searchByContent(fs *FileSystem, query, searchPath string) []SearchResult {
	var results []SearchResult
	abs, err := fs.resolvePath(searchPath)
	if err != nil {
		return results
	}

	re, err := regexp.Compile(query)
	if err != nil {
		return results
	}

	binaryExts := map[string]bool{
		".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
		".webp": true, ".svg": true, ".ico": true, ".pdf": true,
		".zip": true, ".tar": true, ".gz": true, ".woff": true,
		".woff2": true, ".ttf": true, ".eot": true, ".mp4": true,
		".mp3": true, ".wav": true, ".bin": true, ".exe": true,
	}

	filepath.WalkDir(abs, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if binaryExts[ext] {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		rel, _ := filepath.Rel(fs.root, path)

		for i, line := range lines {
			locs := re.FindStringIndex(line)
			if locs != nil {
				text := strings.TrimSpace(line)
				if len(text) > 200 {
					text = text[:200] + "..."
				}
				results = append(results, SearchResult{
					File: d.Name(),
					Line: i + 1,
					Col:  locs[0] + 1,
					Text: text,
					Path: "/" + rel,
				})
			}
		}

		return nil
	})

	return results
}

func handleTerminal(username string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}
		defer conn.Close()

		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/bash"
		}

		cmd := exec.Command(shell)
		cmd.Env = append(os.Environ(),
			fmt.Sprintf("HOME=/home/%s", username),
			"TERM=xterm-256color",
		)

		homeDir := fmt.Sprintf("/home/%s", username)
		cmd.Dir = homeDir

		ptmx, err := pty.Start(cmd)
		if err != nil {
			log.Printf("PTY start error: %v", err)
			return
		}
		defer ptmx.Close()

		done := make(chan struct{})

		go func() {
			buf := make([]byte, 4096)
			for {
				n, err := ptmx.Read(buf)
				if err != nil {
					close(done)
					return
				}
				conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteMessage(websocket.BinaryMessage, buf[:n]); err != nil {
					return
				}
			}
		}()

		go func() {
			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					ptmx.Close()
					return
				}
				if len(msg) > 0 {
					ptmx.Write(msg)
				}
			}
		}()

		<-done
	}
}

func runGit(fs *FileSystem, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = fs.Root()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

type GitFileStatus struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

func handleGitStatus(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result := map[string]interface{}{}

		if branch, err := runGit(fs, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
			result["branch"] = strings.TrimSpace(branch)
		}

		if out, err := runGit(fs, "status", "--porcelain=v1"); err == nil {
			var staged, modified, untracked []GitFileStatus
			lines := strings.Split(strings.TrimSpace(out), "\n")
			for _, line := range lines {
				if len(line) < 4 {
					continue
				}
				xy := line[:2]
				file := line[3:]
				rel, _ := filepath.Rel(fs.Root(), filepath.Join(fs.Root(), file))
				entry := GitFileStatus{Name: filepath.Base(file), Path: "/" + rel}

				switch xy {
				case "A ", "AM", "M ", "MM", "D ", "R ", "C ":
					entry.Status = "added"
					staged = append(staged, entry)
				case " M", " D", " R", " C":
					entry.Status = "modified"
					modified = append(modified, entry)
				case "??":
					entry.Status = "untracked"
					untracked = append(untracked, entry)
				}
			}
			result["staged"] = staged
			result["modified"] = modified
			result["untracked"] = untracked
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

type GitLogEntry struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Author  string `json:"author"`
	Date    string `json:"date"`
}

func handleGitLog(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := r.URL.Query().Get("limit")
		if limit == "" {
			limit = "20"
		}

		out, err := runGit(fs, "log", "--pretty=format:%H|%an|%ai|%s", "-n", limit)
		if err != nil {
			http.Error(w, "not a git repository", http.StatusBadRequest)
			return
		}

		var entries []GitLogEntry
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			parts := strings.SplitN(line, "|", 4)
			if len(parts) < 4 {
				continue
			}
			entries = append(entries, GitLogEntry{
				Hash:    parts[0][:8],
				Message: parts[3],
				Author:  parts[1],
				Date:    parts[2],
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	}
}

func handleGitDiff(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ref := r.URL.Query().Get("ref")
		args := []string{"diff", "--color=never"}
		if ref != "" {
			args = append(args, ref)
		}

		out, err := runGit(fs, args...)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"diff": ""})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"diff": out})
	}
}

func handleGitCommit(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		message := r.FormValue("message")
		if message == "" {
			http.Error(w, "message is required", http.StatusBadRequest)
			return
		}

		if _, err := runGit(fs, "add", "-A"); err != nil {
			http.Error(w, "git add failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if out, err := runGit(fs, "commit", "-m", message); err != nil {
			http.Error(w, "git commit failed: "+string(out)+" "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

func handleGitBranch(fs *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			out, err := runGit(fs, "branch", "--list")
			if err != nil {
				http.Error(w, "not a git repository", http.StatusBadRequest)
				return
			}

			var branches []string
			var current string
			for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
				name := strings.TrimSpace(line)
				if strings.HasPrefix(name, "* ") {
					current = name[2:]
					branches = append(branches, current)
				} else if name != "" {
					branches = append(branches, name)
				}
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"current":  current,
				"branches": branches,
			})
			return
		}

		if r.Method == http.MethodPost {
			branch := r.FormValue("branch")
			if branch == "" {
				http.Error(w, "branch is required", http.StatusBadRequest)
				return
			}

			if _, err := runGit(fs, "checkout", branch); err != nil {
				http.Error(w, "checkout failed: "+err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		}

		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
