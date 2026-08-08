package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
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

	frontend "webterm/frontend"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	username := os.Getenv("USER")
	if username == "" {
		log.Fatal("USER environment variable is required")
	}

	fileSys := NewFileSystem(username)
	initOpenCode()

	distFS, err := fs.Sub(frontend.Dist, "dist")
	if err != nil {
		log.Fatalf("failed to load embedded frontend: %v", err)
	}
	fileServer := http.FileServer(http.FS(distFS))

	mux := http.NewServeMux()

	// API routes — registered first, take priority
	mux.HandleFunc("GET /api/fs/list", handleFSList(fileSys))
	mux.HandleFunc("POST /api/fs/mkdir", handleFSMkdir(fileSys))
	mux.HandleFunc("POST /api/fs/delete", handleFSDelete(fileSys))
	mux.HandleFunc("POST /api/fs/rename", handleFSRename(fileSys))
	mux.HandleFunc("GET /api/files/read", handleFileRead(fileSys))
	mux.HandleFunc("POST /api/files/write", handleFileWrite(fileSys))
	mux.HandleFunc("GET /api/search", handleSearch(fileSys))
	mux.HandleFunc("/api/terminal/ws", handleTerminal(username))
	mux.HandleFunc("POST /api/terminal/exec", handleTerminalExec(username))
	mux.HandleFunc("GET /api/git/status", handleGitStatus(fileSys))
	mux.HandleFunc("GET /api/git/log", handleGitLog(fileSys))
	mux.HandleFunc("GET /api/git/diff", handleGitDiff(fileSys))
	mux.HandleFunc("POST /api/git/commit", handleGitCommit(fileSys))
	mux.HandleFunc("GET /api/git/branch", handleGitBranchGet(fileSys))
	mux.HandleFunc("POST /api/git/branch", handleGitBranchPost(fileSys))

	// OpenCode
	mux.HandleFunc("GET /api/opencode/status", handleOCStatus)
	mux.HandleFunc("/api/opencode/proxy/", handleOCProxy)

	// SPA catch-all — serves index.html for client-side routing
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		assetPath := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/"), "./")
		if assetPath == "" {
			assetPath = "index.html"
		}

		info, err := fs.Stat(distFS, assetPath)
		if err != nil || info.IsDir() {
			// SPA fallback: serve index.html for client-side routing
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			f, err := distFS.Open("index.html")
			if err != nil {
				http.NotFound(w, r)
				return
			}
			defer f.Close()
			io.Copy(w, f)
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	log.Printf("WebTerm starting on %s for user %s", addr, username)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func readJSONBody(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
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

func handleFSMkdir(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Path string `json:"path"`
		}
		if err := readJSONBody(r, &body); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		if body.Path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}
		if err := fileSys.CreateDir(body.Path); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleFSDelete(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Path string `json:"path"`
		}
		if err := readJSONBody(r, &body); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		if body.Path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}
		if err := fileSys.Delete(body.Path); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleFSRename(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			OldPath string `json:"old_path"`
			NewPath string `json:"new_path"`
		}
		if err := readJSONBody(r, &body); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		if body.OldPath == "" || body.NewPath == "" {
			http.Error(w, "old_path and new_path are required", http.StatusBadRequest)
			return
		}
		if err := fileSys.Rename(body.OldPath, body.NewPath); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleFileRead(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get("path")
		if path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}

		content, err := fileSys.ReadFile(path)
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

func handleFileWrite(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		}
		if err := readJSONBody(r, &body); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		if body.Path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}

		if err := fileSys.WriteFile(body.Path, body.Content); err != nil {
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

func handleSearch(fileSys *FileSystem) http.HandlerFunc {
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
			results = searchByFilename(fileSys, query, searchPath)
		} else {
			results = searchByContent(fileSys, query, searchPath)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}

func searchByFilename(fileSys *FileSystem, query, searchPath string) []SearchResult {
	var results []SearchResult
	abs, err := fileSys.resolvePath(searchPath)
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
			rel, _ := filepath.Rel(fileSys.root, path)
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

func searchByContent(fileSys *FileSystem, query, searchPath string) []SearchResult {
	var results []SearchResult
	abs, err := fileSys.resolvePath(searchPath)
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
		rel, _ := filepath.Rel(fileSys.root, path)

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
			"COLUMNS=120",
			"LINES=40",
		)

		homeDir := fmt.Sprintf("/home/%s", username)
		cmd.Dir = homeDir

		ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 40, Cols: 120})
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
					var resize struct {
						Type string `json:"type"`
						Cols uint16 `json:"cols"`
						Rows uint16 `json:"rows"`
					}
					if json.Unmarshal(msg, &resize) == nil && resize.Type == "resize" && resize.Cols > 0 && resize.Rows > 0 {
						pty.Setsize(ptmx, &pty.Winsize{Rows: resize.Rows, Cols: resize.Cols})
						continue
					}
					ptmx.Write(msg)
				}
			}
		}()

		<-done
	}
}

func handleTerminalExec(username string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Command string `json:"command"`
		}
		if err := readJSONBody(r, &body); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		if body.Command == "" {
			http.Error(w, "command is required", http.StatusBadRequest)
			return
		}

		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/bash"
		}
		homeDir := fmt.Sprintf("/home/%s", username)

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, shell, "-c", body.Command)
		cmd.Dir = homeDir
		cmd.Env = append(os.Environ(),
			fmt.Sprintf("HOME=%s", homeDir),
			"TERM=xterm-256color",
		)

		out, err := cmd.CombinedOutput()
		result := map[string]interface{}{
			"output":   string(out),
			"exitCode": 0,
		}
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				result["exitCode"] = ee.ExitCode()
				result["error"] = string(out)
			} else {
				result["exitCode"] = -1
				result["error"] = err.Error()
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func runGit(fileSys *FileSystem, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = fileSys.Root()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

type GitFileStatus struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

func handleGitStatus(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result := map[string]interface{}{}

		if branch, err := runGit(fileSys, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
			result["branch"] = strings.TrimSpace(branch)
		}

		if out, err := runGit(fileSys, "status", "--porcelain=v1"); err == nil {
			var staged, modified, untracked []GitFileStatus
			lines := strings.Split(strings.TrimSpace(out), "\n")
			for _, line := range lines {
				if len(line) < 4 {
					continue
				}
				xy := line[:2]
				file := line[3:]
				rel, _ := filepath.Rel(fileSys.Root(), filepath.Join(fileSys.Root(), file))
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

func handleGitLog(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := r.URL.Query().Get("limit")
		if limit == "" {
			limit = "20"
		}

		out, err := runGit(fileSys, "log", "--pretty=format:%H|%an|%ai|%s", "-n", limit)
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

func handleGitDiff(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ref := r.URL.Query().Get("ref")
		args := []string{"diff", "--color=never"}
		if ref != "" {
			args = append(args, ref)
		}

		out, err := runGit(fileSys, args...)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"diff": ""})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"diff": out})
	}
}

func handleGitCommit(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Message string `json:"message"`
		}
		if err := readJSONBody(r, &body); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		if body.Message == "" {
			http.Error(w, "message is required", http.StatusBadRequest)
			return
		}

		if _, err := runGit(fileSys, "add", "-A"); err != nil {
			http.Error(w, "git add failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if out, err := runGit(fileSys, "commit", "-m", body.Message); err != nil {
			http.Error(w, "git commit failed: "+string(out)+" "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

func handleGitBranchGet(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		out, err := runGit(fileSys, "branch", "--list")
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
	}
}

func handleGitBranchPost(fileSys *FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Branch string `json:"branch"`
		}
		if err := readJSONBody(r, &body); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		if body.Branch == "" {
			http.Error(w, "branch is required", http.StatusBadRequest)
			return
		}

		if _, err := runGit(fileSys, "checkout", body.Branch); err != nil {
			http.Error(w, "checkout failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}
