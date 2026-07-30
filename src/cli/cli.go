package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Output struct {
	OK            bool        `json:"ok"`
	Message       string      `json:"message,omitempty"`
	Session       string      `json:"session,omitempty"`
	DownloadToken string      `json:"download_token,omitempty"`
	Items         interface{} `json:"items,omitempty"`
	Uploaded      []string    `json:"uploaded,omitempty"`
	Deleted       string      `json:"deleted,omitempty"`
	Path          string      `json:"path,omitempty"`
}

type App struct {
	BaseURL string
}

func Run(args []string) int {
	if len(args) == 0 {
		usage()
		return 1
	}
	app := &App{BaseURL: env("FS_BASE_URL", "http://localhost:9000")}
	switch args[0] {
	case "login":
		return app.login(args[1:])
	case "token":
		return app.token(args[1:])
	case "list":
		return app.list(args[1:])
	case "detail":
		return app.detail(args[1:])
	case "view":
		return app.view(args[1:])
	case "edit":
		return app.edit(args[1:])
	case "save":
		return app.save(args[1:])
	case "upload":
		return app.upload(args[1:])
	case "download":
		return app.download(args[1:])
	case "delete":
		return app.delete(args[1:])
	default:
		usage()
		return 1
	}
}

func (a *App) login(args []string) int {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	username := fs.String("username", env("FS_USERNAME", "admin"), "username")
	password := fs.String("password", env("FS_PASSWORD", "admin"), "password")
	_ = fs.Parse(args)
	body := url.Values{"username": {*username}, "password": {*password}}
	return a.doRequest(http.MethodPost, "/api/login", []byte(body.Encode()), "application/x-www-form-urlencoded", "")
}

func (a *App) token(args []string) int {
	fs := flag.NewFlagSet("token", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	_ = fs.Parse(args)
	return a.doRequest(http.MethodPost, "/api/token", nil, "", *session)
}

func (a *App) list(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	dir := fs.String("dir", "", "relative dir")
	sortBy := fs.String("sort", "name", "sort field: name|time|size")
	order := fs.String("order", "asc", "sort order: asc|desc")
	_ = fs.Parse(args)
	q := url.Values{"dir": {*dir}, "sort": {*sortBy}, "order": {*order}}
	return a.doRequest(http.MethodGet, "/api/list?"+q.Encode(), nil, "", *session)
}

func (a *App) detail(args []string) int {
	fs := flag.NewFlagSet("detail", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	path := fs.String("path", "", "relative file or dir path")
	_ = fs.Parse(args)
	q := url.Values{"path": {*path}}
	return a.doRequest(http.MethodGet, "/api/detail?"+q.Encode(), nil, "", *session)
}

func (a *App) view(args []string) int {
	fs := flag.NewFlagSet("view", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	path := fs.String("path", "", "relative file path")
	_ = fs.Parse(args)
	q := url.Values{"path": {*path}}
	return a.doRequest(http.MethodGet, "/api/view?"+q.Encode(), nil, "", *session)
}

func (a *App) edit(args []string) int {
	fs := flag.NewFlagSet("edit", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	path := fs.String("path", "", "relative file path")
	content := fs.String("content", "", "text content")
	_ = fs.Parse(args)
	form := url.Values{"path": {*path}, "content": {*content}}
	return a.doRequest(http.MethodPost, "/api/save", []byte(form.Encode()), "application/x-www-form-urlencoded", *session)
}

func (a *App) save(args []string) int {
	return a.edit(args)
}

func (a *App) upload(args []string) int {
	fs := flag.NewFlagSet("upload", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	dir := fs.String("dir", "", "relative dir")
	_ = fs.Parse(args)
	files := fs.Args()
	if len(files) == 0 {
		return writeErr(fmt.Errorf("no files provided"))
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, file := range files {
		if err := addFile(mw, file); err != nil {
			return writeErr(err)
		}
	}
	_ = mw.Close()
	q := url.Values{"dir": {*dir}}
	return a.doRequest(http.MethodPost, "/api/upload?"+q.Encode(), buf.Bytes(), mw.FormDataContentType(), *session)
}

func (a *App) download(args []string) int {
	fs := flag.NewFlagSet("download", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	token := fs.String("token", "", "download token")
	path := fs.String("path", "", "relative file path")
	out := fs.String("out", "", "output file")
	_ = fs.Parse(args)
	q := url.Values{"path": {*path}}
	if *token != "" {
		q.Set("token", *token)
	}
	endpoint := a.BaseURL + "/download?" + q.Encode()
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return writeErr(err)
	}
	if *session != "" {
		req.AddCookie(&http.Cookie{Name: "fs_session", Value: *session})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return writeErr(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return writeErr(fmt.Errorf("download failed: %s", resp.Status))
	}
	var dst io.Writer = os.Stdout
	var f *os.File
	if *out != "" {
		f, err = os.Create(*out)
		if err != nil {
			return writeErr(err)
		}
		defer f.Close()
		dst = f
	}
	if _, err := io.Copy(dst, resp.Body); err != nil {
		return writeErr(err)
	}
	if *out != "" {
		return writeJSON(Output{OK: true, Path: *out})
	}
	return 0
}

func (a *App) delete(args []string) int {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	session := fs.String("session", "", "session token")
	path := fs.String("path", "", "relative file path")
	_ = fs.Parse(args)
	q := url.Values{"path": {*path}}
	return a.doRequest(http.MethodDelete, "/api/delete?"+q.Encode(), nil, "", *session)
}

func (a *App) doRequest(method, path string, body []byte, contentType, session string) int {
	req, err := http.NewRequest(method, a.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return writeErr(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if session != "" {
		req.AddCookie(&http.Cookie{Name: "fs_session", Value: session})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return writeErr(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return writeErr(fmt.Errorf("%s", strings.TrimSpace(string(data))))
	}
	_, _ = os.Stdout.Write(data)
	if len(data) == 0 || data[len(data)-1] != '\n' {
		fmt.Println()
	}
	return 0
}

func addFile(mw *multipart.Writer, file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	part, err := mw.CreateFormFile("file", filepath.Base(file))
	if err != nil {
		return err
	}
	_, err = io.Copy(part, f)
	return err
}

func writeJSON(out Output) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return writeErr(err)
	}
	return 0
}

func writeErr(err error) int {
	fmt.Fprintln(os.Stderr, err)
	return 1
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: fs <login|token|list|detail|upload|download|delete> [flags]")
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
