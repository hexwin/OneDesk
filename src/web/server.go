package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"file-server/core"
)

type Server struct {
	core    *core.Manager
	port    string
	html    *templates
	adapter *adapterManager
}

type adapterManager struct {
	cmd     *exec.Cmd
	port    int
	mu      sync.Mutex
	running bool
}

type templates struct {
	login *template.Template
	main  *template.Template
	text  *template.Template
	help  *template.Template
}

type textPageData struct {
	Name            string
	Path            string
	CurrentDir      string
	ParentDir       string
	HasParent       bool
	Content         string
	SizeFmt         string
	TimeFmt         string
	LineCount       int
	Editable        bool
	EditMode        bool
	Language        string
	ExpectedModTime string
	Msg             string
	Ok              bool
}

// sharedCSS holds the design tokens (light/dark) and every shared component
// class used across all pages. It is injected into each template via the
// `css` FuncMap so all four pages share one source of truth for styling.
const sharedCSS = `:root{--bg:#ffffff;--card:#ffffff;--muted:#f4f4f5;--muted-2:#e4e4e7;--fg:#18181b;--muted-fg:#71717a;--border:#e4e4e7;--input:#e4e4e7;--primary:#18181b;--primary-fg:#fafafa;--primary-hover:#27272a;--danger:#ef4444;--danger-fg:#fafafa;--success:#16a34a;--code-bg:#f4f4f5;--ring:#18181b;--radius:12px;--radius-sm:8px}
[data-theme="dark"]{--bg:#09090b;--card:#0f0f11;--muted:#1f1f23;--muted-2:#27272a;--fg:#fafafa;--muted-fg:#a1a1aa;--border:#27272a;--input:#27272a;--primary:#fafafa;--primary-fg:#18181b;--primary-hover:#e4e4e7;--danger:#f87171;--danger-fg:#18181b;--success:#4ade80;--code-bg:#18181b;--ring:#d4d4d8}
*{box-sizing:border-box;margin:0;padding:0}body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;background:var(--bg);color:var(--fg);line-height:1.5;-webkit-font-smoothing:antialiased}a{color:inherit;text-decoration:none}code,pre,.mono{font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace}
.btn,.actions a,.actions button,.toolbar a,.toolbar button{display:inline-flex;align-items:center;justify-content:center;gap:6px;border:1px solid var(--border);background:var(--card);color:var(--fg);text-decoration:none;padding:8px 12px;border-radius:var(--radius-sm);cursor:pointer;font-size:14px;line-height:1.2;transition:background .15s,border-color .15s,color .15s;white-space:nowrap}.btn:hover,.actions a:hover,.toolbar a:hover{background:var(--muted)}.btn-primary,.actions button.primary{background:var(--primary);border-color:var(--primary);color:var(--primary-fg)}.btn-primary:hover,.actions button.primary:hover{background:var(--primary-hover);border-color:var(--primary-hover)}.btn-danger{color:var(--danger)}.btn-danger:hover{background:var(--danger);border-color:var(--danger);color:var(--danger-fg)}.btn-sm{padding:2px 6px;font-size:12px;line-height:1}
input[type=text],input[type=password],textarea{width:100%;padding:9px 11px;border:1px solid var(--input);border-radius:var(--radius-sm);background:var(--card);color:var(--fg);font-size:14px;outline:none;transition:border-color .15s,box-shadow .15s}input:focus,textarea:focus{border-color:var(--ring);box-shadow:0 0 0 3px color-mix(in srgb,var(--ring) 18%,transparent)}input[type=file]{color:var(--muted-fg);font-size:13px}
.theme-toggle{display:inline-flex;align-items:center;justify-content:center;width:38px;height:38px;padding:0;border:1px solid var(--border);background:var(--card);color:var(--fg);border-radius:var(--radius-sm);cursor:pointer;font-size:16px;line-height:1}.theme-toggle:hover{background:var(--muted)}.icon-sun,.icon-moon{display:none}[data-theme="dark"] .icon-sun{display:inline}[data-theme="light"] .icon-moon{display:inline}
.app{display:grid;grid-template-columns:264px 1fr;min-height:100vh}.sidebar{background:var(--card);border-right:1px solid var(--border);padding:18px 16px;display:flex;flex-direction:column;min-height:0}.brand{font-weight:700;font-size:16px;color:var(--fg);margin-bottom:14px}.side-label{font-size:11px;color:var(--muted-fg);text-transform:uppercase;letter-spacing:.05em;margin-bottom:6px}.main{padding:24px 32px;min-width:0}.topbar{display:flex;justify-content:space-between;align-items:center;margin-bottom:22px;gap:16px;flex-wrap:wrap}.title{font-size:22px;font-weight:700;letter-spacing:-.01em}.subtitle{color:var(--muted-fg);margin-top:4px;font-size:13px}.actions{display:flex;gap:10px;align-items:center;flex-wrap:wrap;justify-content:flex-end}
.search-box{position:relative;margin-bottom:12px}.search-box input{padding:8px 10px 8px 30px;font-size:13px}.search-box .icon{position:absolute;left:8px;top:50%;transform:translateY(-50%);color:var(--muted-fg);font-size:13px;pointer-events:none}.tree-wrap{flex:1;overflow:auto;margin:0 -6px;padding:0 6px}.tree,.tree ul{list-style:none;padding-left:14px}.tree{padding-left:2px}.tnode{position:relative}.tree-link{display:inline-block;color:var(--muted-fg);padding:2px 4px;border-radius:6px;font-size:13px;word-break:break-all;max-width:100%}.tree-link:hover{background:var(--muted);color:var(--fg)}.tree-link.file{color:var(--muted-fg)}.tnode.is-dir>.tree-link{color:var(--fg);font-weight:500}.caret{display:inline-block;width:14px;color:var(--muted-fg);cursor:pointer;font-size:11px;user-select:none}.tnode.hide{display:none}#tree.hide-files .tnode.is-file{display:none}.tnode.collapsed>ul{display:none}.tnode.match>.tree-link{background:var(--muted-2);color:var(--fg)}.tree-empty{color:var(--muted-fg);font-size:12px;padding:8px 4px}
.panel{background:var(--card);border:1px solid var(--border);border-radius:var(--radius);overflow:hidden}.pathbar{display:flex;justify-content:space-between;gap:12px;align-items:center;background:var(--muted);border:1px solid var(--border);border-radius:var(--radius);padding:12px 16px;margin-bottom:16px;color:var(--muted-fg);font-size:14px}.pathbar code{color:var(--fg)}.pathbar a{color:var(--primary);font-weight:500}.msg{padding:10px 14px;border-radius:var(--radius-sm);margin-bottom:14px;font-size:14px}.msg-ok{background:color-mix(in srgb,var(--success) 14%,transparent);color:var(--success);border:1px solid color-mix(in srgb,var(--success) 40%,transparent)}.msg-err{background:color-mix(in srgb,var(--danger) 14%,transparent);color:var(--danger);border:1px solid color-mix(in srgb,var(--danger) 40%,transparent)}
.table{width:100%;border-collapse:collapse}.table th,.table td{padding:13px 16px;border-bottom:1px solid var(--border);text-align:left;font-size:14px}.table th{background:var(--muted);color:var(--muted-fg);font-weight:500;font-size:13px}.table th a{color:var(--muted-fg)}.table th a:hover{color:var(--fg)}.table tbody tr:last-child td{border-bottom:none}.name-cell a{color:var(--fg)}.name-cell a:hover{color:var(--primary)}.size-cell{width:110px;text-align:right;color:var(--muted-fg)}.time-cell{width:190px;color:var(--muted-fg)}.action-cell{width:200px;text-align:right;white-space:nowrap}.action-cell a{color:var(--primary);margin-left:14px}.action-cell a.danger{color:var(--danger)}.action-cell a:hover{opacity:.8}.empty{text-align:center;padding:56px;color:var(--muted-fg)}.upload-inline{display:flex;gap:10px;align-items:center}
.card{background:var(--card);border:1px solid var(--border);border-radius:var(--radius);padding:20px;margin-bottom:16px}.meta{display:flex;gap:18px;flex-wrap:wrap;font-size:13px;color:var(--muted-fg);margin-bottom:12px}.toolbar{display:flex;gap:10px;align-items:center;margin-bottom:12px;flex-wrap:wrap}.label{display:block;font-size:13px;color:var(--muted-fg);margin-bottom:5px}textarea{min-height:64vh;font-size:14px;line-height:1.6;resize:vertical}.readonly{background:var(--code-bg);border:1px solid var(--border);border-radius:var(--radius-sm);padding:16px;min-height:64vh;overflow:auto}.readonly pre{margin:0;white-space:pre-wrap;word-break:break-word}.readonly code,.code-block{font-size:14px;line-height:1.6}.code-block{background:var(--code-bg);border:1px solid var(--border);border-radius:var(--radius-sm);padding:14px;margin-top:10px;overflow:auto;color:var(--fg);white-space:pre;word-break:break-all}.token.keyword{color:#a626a4}.token.string{color:#50a14f}.token.number{color:#986801}.token.comment{color:#8c8c8c;font-style:italic}.token.punctuation{color:#383a42}[data-theme="dark"] .token.keyword{color:#c678dd}[data-theme="dark"] .token.string{color:#98c379}[data-theme="dark"] .token.number{color:#d19a66}[data-theme="dark"] .token.comment{color:#7f848e}[data-theme="dark"] .token.punctuation{color:#abb2bf}
.login-wrap{min-height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center;padding:24px}.login-card{background:var(--card);border:1px solid var(--border);border-radius:var(--radius);box-shadow:0 4px 24px rgba(0,0,0,.06);padding:36px;width:100%;max-width:360px}.login-card h1{font-size:20px;margin-bottom:22px;text-align:center}.login-card .label{margin-top:14px}.login-card .btn-primary{width:100%;margin-top:22px;padding:10px}.login-err{color:var(--danger);font-size:13px;text-align:center;margin-bottom:10px}.login-top{position:fixed;top:16px;right:16px}
.help-list{padding-left:20px;color:var(--muted-fg);line-height:1.9}.container{max-width:1000px;margin:0 auto}.topbar-right{display:flex;gap:10px;align-items:center}`

// themeJS is the no-flash theme initializer plus the toggle handler, injected
// into each page <head>. It follows the system preference on first visit and
// persists the user's choice in localStorage afterwards.
const themeJS = `(function(){var k='fs-theme';var d=document.documentElement;var s=localStorage.getItem(k);if(s!=='light'&&s!=='dark'){s=(window.matchMedia&&window.matchMedia('(prefers-color-scheme: dark)').matches)?'dark':'light';}d.setAttribute('data-theme',s);})();
function toggleTheme(){var d=document.documentElement;var cur=d.getAttribute('data-theme')==='dark'?'dark':'light';var next=cur==='dark'?'light':'dark';d.setAttribute('data-theme',next);try{localStorage.setItem('fs-theme',next);}catch(e){}}`

const textHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Name}} - 文件服务</title>
<style>{{css}}</style>
<script>{{themeJS}}</script>
</head>
<body>
<div class="container" style="padding:24px 24px 56px">
  <div class="topbar">
    <div><div class="title">{{.Name}}</div><div class="subtitle">/{{.Path}}</div></div>
    <div class="actions">
      <button class="theme-toggle" onclick="toggleTheme()" title="切换主题"><span class="icon-sun">☀</span><span class="icon-moon">☾</span></button>
      <a class="btn" href="/?dir={{.CurrentDir}}">返回列表</a>
      {{if .EditMode}}<a class="btn" href="/view?path={{.Path}}">取消</a>{{else}}{{if .Editable}}<a class="btn btn-primary" href="/edit?path={{.Path}}">编辑</a>{{end}}{{end}}
    </div>
  </div>
  {{if .Msg}}<div class="msg {{if .Ok}}msg-ok{{else}}msg-err{{end}}">{{.Msg}}</div>{{end}}
  <div class="card">
    <div class="meta"><span>大小：{{.SizeFmt}}</span><span>行数：{{.LineCount}}</span><span>修改时间：{{.TimeFmt}}</span></div>
    {{if .EditMode}}
    <form method="post" action="/save">
      <input type="hidden" name="path" value="{{.Path}}">
      <input type="hidden" name="expected_mod_time" value="{{.ExpectedModTime}}">
      <div class="toolbar"><button class="btn btn-primary" type="submit">保存</button></div>
      <textarea name="content" spellcheck="false">{{.Content}}</textarea>
    </form>
    {{else}}
    <div class="readonly"><pre><code class="language-{{.Language}}" data-language="{{.Language}}">{{.Content}}</code></pre></div>
    <script>
    (function(){
      var code = document.querySelector('code[data-language]');
      if (!code) return;
      var raw = code.textContent;
      var esc = function(s){return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');};
      var html = esc(raw);
      var patterns = [
        [/\/\/.*$/gm, 'comment'],
        [/\/\*[\s\S]*?\*\//g, 'comment'],
        [/'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"/g, 'string'],
        [/\b(?:function|return|if|else|for|while|switch|case|break|continue|const|let|var|class|struct|package|import|type|func|public|private|protected|static|final|new|try|catch|throw|throws|true|false|null|nil|undefined)\b/g, 'keyword'],
        [/\b\d+(?:\.\d+)?\b/g, 'number'],
      ];
      patterns.forEach(function(p){ html = html.replace(p[0], function(m){ return '<span class="token ' + p[1] + '">' + m + '</span>'; }); });
      code.innerHTML = html;
    })();
    </script>
    {{end}}
  </div>
</div>
</body>
</html>`

type pageData struct {
	Items         []core.Item
	Tree          []core.TreeNode
	CurrentDir    string
	ParentDir     string
	HasParent     bool
	Sort          string
	Order         string
	NextNameOrder string
	NextTimeOrder string
	NextSizeOrder string
	Msg           string
	Ok            bool
	DownloadToken string
}

const loginHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>登录 - 文件服务</title>
<style>{{css}}</style>
<script>{{themeJS}}</script>
</head>
<body>
<div class="login-top"><button class="theme-toggle" onclick="toggleTheme()" title="切换主题"><span class="icon-sun">☀</span><span class="icon-moon">☾</span></button></div>
<div class="login-wrap"><div class="login-card"><h1>📁 文件服务</h1>{{if .}}<div class="login-err">{{.}}</div>{{end}}<form method="post"><label class="label">用户名</label><input type="text" name="username" autofocus required><label class="label">密码</label><input type="password" name="password" required><button class="btn btn-primary" type="submit">登 录</button></form></div></div>
</body>
</html>`

const mainHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>File Server</title>
<style>{{css}}</style>
<script>{{themeJS}}</script>
</head>
<body>
<div class="app">
  <aside class="sidebar">
    <div class="brand">File Server</div>
    <div class="search-box"><span class="icon">🔍</span><input id="treeSearch" type="text" placeholder="搜索文件名…" autocomplete="off"></div>
    <div class="side-label">Directory tree <button class="btn btn-sm" id="locateBtn" onclick="locateCurrentDir()" title="定位当前目录">📍</button></div>
    <div class="tree-wrap">
      {{if .Tree}}<ul class="tree hide-files" id="tree">{{template "treeNode" .Tree}}</ul>{{else}}<div class="tree-empty">No files</div>{{end}}
    </div>
  </aside>
  <main class="main">
    <div class="topbar">
      <div><div class="title">Files</div><div class="subtitle">Browse, upload, view, edit, download.</div></div>
      <div class="actions">
        <button class="theme-toggle" onclick="toggleTheme()" title="切换主题"><span class="icon-sun">☀</span><span class="icon-moon">☾</span></button>
        <form class="upload-inline" method="post" action="/upload?dir={{.CurrentDir}}" enctype="multipart/form-data" id="uploadForm"><input type="file" name="file" multiple required><button class="btn btn-primary" type="submit">Upload</button></form>
        <a class="btn" href="/chat">💬 Chat</a>
        <a class="btn" href="/help">Help</a>
        <a class="btn" href="/logout">Logout</a>
      </div>
    </div>
    <div id="fileListArea">
    {{if .Msg}}<div class="msg {{if .Ok}}msg-ok{{else}}msg-err{{end}}">{{.Msg}}</div>{{end}}
    <div class="pathbar"><div>Path: <code>/{{.CurrentDir}}</code></div>{{if .HasParent}}<a href="#" onclick="loadList('{{.ParentDir}}','{{.Sort}}','{{.Order}}');return false;">Up one level</a>{{end}}</div>
    <section class="panel"><table class="table"><thead><tr><th><a href="#" onclick="loadList('{{.CurrentDir}}','name','{{.NextNameOrder}}');return false;">Name</a></th><th class="time-cell"><a href="#" onclick="loadList('{{.CurrentDir}}','time','{{.NextTimeOrder}}');return false;">Modified</a></th><th class="size-cell"><a href="#" onclick="loadList('{{.CurrentDir}}','size','{{.NextSizeOrder}}');return false;">Size</a></th><th class="action-cell">Actions</th></tr></thead><tbody>{{if .Items}}{{range .Items}}<tr><td class="name-cell">{{if .IsDir}}📁 <a href="#" onclick="loadList('{{.Path}}','{{$.Sort}}','{{$.Order}}');return false;">{{.Name}}/</a>{{else}}📄 {{.Name}}{{end}}</td><td class="time-cell">{{.TimeFmt}}</td><td class="size-cell">{{if .IsDir}}-{{else}}{{.SizeFmt}}{{end}}</td><td class="action-cell">{{if .IsDir}}{{else}}<a href="/view?path={{.Path}}">View</a><a href="/download?path={{.Path}}&token={{$.DownloadToken}}">Download</a><a class="danger" href="/delete?path={{.Path}}&dir={{$.CurrentDir}}" onclick="return confirm('Delete {{.Name}}?')">Delete</a>{{end}}</td></tr>{{end}}{{else}}<tr><td class="empty" colspan="4">No files or directories</td></tr>{{end}}</tbody></table></section>
    </div>
  </main>
</div>
{{define "treeNode"}}{{range .}}<li class="tnode{{if .IsDir}} is-dir{{else}} is-file{{end}}" data-name="{{.Name}}" data-path="{{.Path}}">{{if .IsDir}}{{if .Children}}<span class="caret">▾</span>{{else}}<span class="caret"> </span>{{end}}<a class="tree-link" href="#">{{.Name}}</a>{{if .Children}}<ul>{{template "treeNode" .Children}}</ul>{{end}}{{else}}<span class="caret"> </span>{{if editable .Name}}<a class="tree-link file" href="/view?path={{.Path}}">{{.Name}}</a>{{else}}<a class="tree-link file" href="/download?path={{.Path}}">{{.Name}}</a>{{end}}{{end}}</li>{{end}}{{end}}
<script>
var currentDir='{{.CurrentDir}}';
var currentSort='{{.Sort}}';
var currentOrder='{{.Order}}';
function loadList(dir,sort,order){
  var area=document.getElementById('fileListArea');
  if(!area)return;
  area.innerHTML='<div style="text-align:center;padding:40px;color:var(--muted-fg)">Loading...</div>';
  currentDir=dir||'';
  currentSort=sort||'name';
  currentOrder=order||'asc';
  var url='/api/list-html?dir='+encodeURIComponent(dir||'')+'&sort='+encodeURIComponent(sort||'name')+'&order='+encodeURIComponent(order||'asc');
  fetch(url).then(function(r){if(!r.ok)throw new Error(r.statusText);return r.text();}).then(function(html){
    area.innerHTML=html;
    // Update upload form action
    var form=document.getElementById('uploadForm');
    if(form)form.action='/upload?dir='+encodeURIComponent(currentDir);
  }).catch(function(e){
    area.innerHTML='<div class="msg msg-err">Load failed: '+e.message+'</div>';
  });
}
function locateCurrentDir(){
  if(!currentDir)return;
  var tree=document.getElementById('tree');
  if(!tree)return;
  // Find the node matching currentDir
  var target=tree.querySelector('.tnode[data-path="'+currentDir+'"]');
  if(!target){
    // Try to find by matching path segments
    var parts=currentDir.split('/');
    var current=tree;
    parts.forEach(function(part){
      if(!part)return;
      var nodes=current.querySelectorAll(':scope>.tnode.is-dir');
      for(var i=0;i<nodes.length;i++){
        if(nodes[i].getAttribute('data-name')===part){
          current=nodes[i];
          // Expand if collapsed
          if(current.classList.contains('collapsed')){
            current.classList.remove('collapsed');
            var c=current.querySelector(':scope>.caret');
            if(c)c.textContent='▾';
          }
          break;
        }
      }
    });
    target=current;
  }
  if(target){
    // Expand all parents
    var p=target.parentElement;
    while(p&&p!==tree){
      if(p.classList&&p.classList.contains('tnode')){
        p.classList.remove('collapsed');
        var c=p.querySelector(':scope>.caret');
        if(c)c.textContent='▾';
      }
      p=p.parentElement;
    }
    // Scroll into view
    target.scrollIntoView({behavior:'smooth',block:'center'});
    // Highlight briefly
    target.style.background='var(--muted-2)';
    setTimeout(function(){target.style.background='';},2000);
  }
}
(function(){
  var tree=document.getElementById('tree');
  if(!tree)return;
  // Single click on dir link = expand/collapse only
  // Double click on dir link = navigate
  tree.querySelectorAll('.tnode.is-dir>.tree-link').forEach(function(link){
    var clickTimer=null;
    link.addEventListener('click',function(e){
      e.preventDefault();
      var li=link.parentElement;
      if(clickTimer){
        // Double click - navigate
        clearTimeout(clickTimer);
        clickTimer=null;
        var path=li.getAttribute('data-path');
        if(path)loadList(path,currentSort,currentOrder);
      }else{
        // Single click - expand/collapse
        clickTimer=setTimeout(function(){
          clickTimer=null;
          li.classList.toggle('collapsed');
          var c=li.querySelector(':scope>.caret');
          if(c)c.textContent=li.classList.contains('collapsed')?'▸':'▾';
        },250);
      }
    });
  });
  // Caret click = expand/collapse
  tree.querySelectorAll('.tnode.is-dir>.caret').forEach(function(c){
    c.addEventListener('click',function(e){
      e.preventDefault();
      var li=c.parentElement;
      li.classList.toggle('collapsed');
      c.textContent=li.classList.contains('collapsed')?'▸':'▾';
    });
  });
  function fuzzy(text,q){var i=0;for(var j=0;j<text.length&&i<q.length;j++){if(text[j]===q[i])i++;}return i===q.length;}
  var search=document.getElementById('treeSearch');
  if(!search)return;
  search.addEventListener('input',function(){
    var q=search.value.trim().toLowerCase();
    var nodes=tree.querySelectorAll('.tnode');
    nodes.forEach(function(n){
      n.classList.remove('match');
      n.classList.remove('hide');
    });
    if(!q){tree.classList.add('hide-files');return;}
    tree.classList.remove('hide-files');
    nodes.forEach(function(n){n.classList.add('hide');});
    nodes.forEach(function(n){
      var name=(n.getAttribute('data-name')||'').toLowerCase();
      if(fuzzy(name,q)){
        n.classList.remove('hide');
        n.classList.add('match');
        var p=n.parentElement;
        while(p&&p!==tree){
          if(p.classList&&p.classList.contains('tnode')){
            p.classList.remove('hide');
            p.classList.remove('collapsed');
            var caret=p.querySelector(':scope>.caret');
            if(caret)caret.textContent='▾';
          }
          p=p.parentElement;
        }
      }
    });
  });
})();
</script>
</body>
</html>`

const helpHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Help - File Server</title>
<style>{{css}}</style>
<script>{{themeJS}}</script>
</head>
<body>
<div class="app">
  <aside class="sidebar"><div class="brand">File Server</div></aside>
  <main class="main" style="max-width:980px">
    <div class="topbar">
      <div class="title">Help</div>
      <div class="actions">
        <button class="theme-toggle" onclick="toggleTheme()" title="切换主题"><span class="icon-sun">☀</span><span class="icon-moon">☾</span></button>
        <a class="btn" href="/">Files</a>
        <a class="btn" href="/chat">💬 Chat</a>
        <a class="btn" href="/logout">Logout</a>
      </div>
    </div>
    <section class="card"><h2 style="font-size:15px;font-weight:600;margin-bottom:10px;color:var(--fg)">Temporary Download Token</h2><p style="color:var(--muted-fg);line-height:1.7;margin-bottom:8px">Use this token for password-free curl downloads during the current session. It only grants download access.</p><pre class="code-block">{{.DownloadToken}}</pre></section>
    <section class="card"><h2 style="font-size:15px;font-weight:600;margin-bottom:10px;color:var(--fg)">curl download</h2><pre class="code-block">curl -O "http://localhost:{{.Port}}/download?path=alpha/demo.txt&token={{.DownloadToken}}"</pre></section>
    <section class="card"><h2 style="font-size:15px;font-weight:600;margin-bottom:10px;color:var(--fg)">CLI workflow</h2><pre class="code-block"># Unix/macOS
cd {{.SrcDir}}
SESSION=$(./fs login | python3 -c 'import json,sys; print(json.load(sys.stdin)["session"])')
./fs list -session "$SESSION"
TOKEN=$(./fs token -session "$SESSION" | python3 -c 'import json,sys; print(json.load(sys.stdin)["download_token"])')
./fs download -token "$TOKEN" -path "alpha/demo.txt" -out /tmp/demo.txt

# Windows (PowerShell)
cd {{.SrcDir}}
$session = (./fs.exe login | ConvertFrom-Json).session
./fs.exe list -session $session
$token = (./fs.exe token -session $session | ConvertFrom-Json).download_token
./fs.exe download -token $token -path "alpha/demo.txt" -out demo.txt</pre></section>
    <section class="card"><h2 style="font-size:15px;font-weight:600;margin-bottom:10px;color:var(--fg)">HTTP API</h2><ul class="help-list"><li>POST /api/login</li><li>POST /api/token</li><li>GET /api/list</li><li>GET /api/detail</li><li>GET /api/search</li><li>GET /api/view</li><li>POST /api/save</li><li>POST /api/upload</li><li>DELETE /api/delete</li><li>GET /download</li></ul></section>
  </main>
</div>
</body>
</html>`

func NewServer(m *core.Manager, port string) (*Server, error) {
	funcs := template.FuncMap{
		"editable": textEditable,
		"css":      func() template.CSS { return template.CSS(sharedCSS) },
		"themeJS":  func() template.JS { return template.JS(themeJS) },
	}
	return &Server{
		core: m,
		port: port,
		html: &templates{
			login: template.Must(template.New("login").Funcs(funcs).Parse(loginHTML)),
			main:  template.Must(template.New("main").Funcs(funcs).Parse(mainHTML)),
			text:  template.Must(template.New("text").Funcs(funcs).Parse(textHTML)),
			help:  template.Must(template.New("help").Funcs(funcs).Parse(helpHTML)),
		},
		adapter: &adapterManager{port: 9200},
	}, nil
}

const chatHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Chat - File Server</title>
<style>{{css}}</style>
<script>{{themeJS}}</script>
<style>
.chat-layout{display:grid;grid-template-columns:264px 1fr;min-height:100vh}
.chat-sidebar{background:var(--card);border-right:1px solid var(--border);padding:18px 16px;display:flex;flex-direction:column}
.chat-sidebar .brand{font-weight:700;font-size:16px;color:var(--fg);margin-bottom:20px}
.chat-sidebar .nav-label{font-size:11px;color:var(--muted-fg);text-transform:uppercase;letter-spacing:.05em;margin-bottom:8px;margin-top:16px}
.chat-sidebar a{display:flex;align-items:center;gap:8px;padding:8px 10px;border-radius:var(--radius-sm);color:var(--muted-fg);font-size:13px;transition:background .15s,color .15s}
.chat-sidebar a:hover{background:var(--muted);color:var(--fg)}
.chat-sidebar a.active{background:var(--muted);color:var(--fg);font-weight:500}
.chat-main{display:flex;flex-direction:column;height:100vh}
.chat-header{display:flex;justify-content:space-between;align-items:center;padding:16px 24px;border-bottom:1px solid var(--border);background:var(--card);flex-shrink:0}
.chat-header h1{font-size:16px;font-weight:600}
.chat-header .actions{display:flex;gap:8px;align-items:center}
.chat-messages{flex:1;overflow-y:auto;padding:24px;display:flex;flex-direction:column;gap:16px;max-width:800px;margin:0 auto;width:100%}
.msg-group{display:flex;gap:12px;align-items:flex-start}
.msg-group.user{flex-direction:row-reverse}
.msg-avatar{width:32px;height:32px;border-radius:50%;display:flex;align-items:center;justify-content:center;font-size:14px;flex-shrink:0;background:var(--muted);border:1px solid var(--border)}
.msg-group.user .msg-avatar{background:var(--primary);color:var(--primary-fg);border-color:var(--primary)}
.msg-content{max-width:70%;display:flex;flex-direction:column;gap:4px}
.msg-bubble-wrap{position:relative;display:inline-block;max-width:100%}
.msg-bubble{padding:12px 16px;border-radius:var(--radius);font-size:14px;line-height:1.7;white-space:pre-wrap;word-break:break-word;background:var(--card);border:1px solid var(--border)}
.msg-group.user .msg-bubble{background:var(--primary);color:var(--primary-fg);border-color:var(--primary)}
.msg-bubble.system{background:transparent;border:none;color:var(--muted-fg);font-size:12px;text-align:center;padding:8px 0}
.msg-bubble.error{color:var(--danger);border-color:color-mix(in srgb,var(--danger) 40%,transparent);background:color-mix(in srgb,var(--danger) 8%,transparent)}
.copy-btn{position:absolute;top:6px;right:6px;padding:4px 8px;border:1px solid var(--border);border-radius:var(--radius-sm);background:var(--card);color:var(--muted-fg);font-size:11px;cursor:pointer;opacity:0;transition:opacity .15s;z-index:10}
.msg-bubble-wrap:hover .copy-btn{opacity:1}
.copy-btn:hover{color:var(--fg);background:var(--muted-2)}
.copy-btn.copied{color:var(--success);border-color:var(--success)}
.msg-time{font-size:11px;color:var(--muted-fg);padding:0 4px}
.msg-group.user .msg-time{text-align:right}
.msg-bubble pre{margin:8px 0 0;padding:12px;background:var(--code-bg);border-radius:var(--radius-sm);overflow-x:auto;font-size:13px;line-height:1.5;border:1px solid var(--border)}
.msg-bubble code{font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:13px}
.msg-bubble p{margin:0}
.msg-bubble p+p{margin-top:8px}
.msg-bubble ul,.msg-bubble ol{margin:8px 0;padding-left:20px}
.msg-bubble li{margin:4px 0}
.msg-bubble strong{font-weight:600}
.msg-bubble em{font-style:italic}
.msg-bubble blockquote{margin:8px 0;padding:8px 12px;border-left:3px solid var(--border);color:var(--muted-fg);background:var(--muted);border-radius:0 var(--radius-sm) var(--radius-sm) 0}
.welcome{display:flex;flex-direction:column;align-items:center;justify-content:center;flex:1;text-align:center;padding:40px}
.welcome-icon{font-size:48px;margin-bottom:16px}
.welcome h2{font-size:20px;font-weight:600;margin-bottom:8px}
.welcome p{color:var(--muted-fg);font-size:14px;max-width:400px;line-height:1.6}
.chat-input-area{padding:16px 24px;border-top:1px solid var(--border);background:var(--card);flex-shrink:0}
.chat-input-box{max-width:800px;margin:0 auto;position:relative}
.chat-input-box textarea{width:100%;padding:14px 16px;padding-right:100px;border:1px solid var(--border);border-radius:var(--radius);background:var(--bg);color:var(--fg);font-size:14px;font-family:inherit;resize:none;outline:none;min-height:52px;max-height:200px;line-height:1.5;transition:border-color .15s}
.chat-input-box textarea:focus{border-color:var(--ring);box-shadow:0 0 0 3px color-mix(in srgb,var(--ring) 12%,transparent)}
.chat-input-box textarea::placeholder{color:var(--muted-fg)}
.chat-input-actions{position:absolute;right:8px;bottom:8px;display:flex;gap:6px;align-items:center}
.chat-input-hint{font-size:11px;color:var(--muted-fg);text-align:center;margin-top:8px}
.send-btn{padding:8px 16px;font-size:13px}
.streaming-dot{display:inline-block;width:8px;height:8px;margin-left:6px;background:var(--primary);border-radius:50%;animation:streamPulse 1.2s ease-in-out infinite;vertical-align:middle}
@keyframes streamPulse{0%,100%{opacity:.2;transform:scale(.8)}50%{opacity:1;transform:scale(1.1)}}
.typing-indicator{display:flex;gap:4px;padding:12px 16px}
.typing-indicator span{width:6px;height:6px;background:var(--muted-fg);border-radius:50%;animation:typing 1.4s infinite}
.typing-indicator span:nth-child(2){animation-delay:.2s}
.typing-indicator span:nth-child(3){animation-delay:.4s}
@keyframes typing{0%,60%,100%{transform:translateY(0);opacity:.4}30%{transform:translateY(-6px);opacity:1}}
</style>
</head>
<body>
<div class="chat-layout">
  <aside class="chat-sidebar">
    <div class="brand">📁 File Server</div>
    <div class="nav-label">Navigation</div>
    <a href="/"><span>📂</span> Files</a>
    <a href="/chat" class="active"><span>💬</span> Chat</a>
    <a href="/help"><span>📖</span> Help</a>
    <div class="nav-label">Actions</div>
    <a href="/logout"><span>🚪</span> Logout</a>
  </aside>
  <div class="chat-main">
    <div class="chat-header">
      <div>
        <h1>💬 Chat with Claude</h1>
        <div class="cwd-display" id="cwdDisplay" style="font-size:12px;color:var(--muted-fg);margin-top:2px">📂 .</div>
      </div>
      <div class="actions">
        <button class="theme-toggle" onclick="toggleTheme()" title="切换主题"><span class="icon-sun">☀</span><span class="icon-moon">☾</span></button>
        <button class="btn" id="clearBtn">Clear</button>
      </div>
    </div>
    <div class="chat-messages" id="chat">
      <div class="welcome" id="welcome">
        <div class="welcome-icon">🤖</div>
        <h2>How can I help you?</h2>
        <p>I can help with coding, writing, analysis, and more. Just type your message below to start a conversation.</p>
        <p style="font-size:12px;color:var(--muted-fg);margin-top:12px">Commands: <code>/cd &lt;dir&gt;</code> change directory · <code>/pwd</code> show current directory</p>
      </div>
    </div>
    <div class="chat-input-area">
      <div class="chat-input-box">
        <textarea id="input" placeholder="Type your message..." rows="1"></textarea>
        <div class="chat-input-actions">
          <button class="btn btn-primary send-btn" id="sendBtn">Send</button>
        </div>
      </div>
      <div class="chat-input-hint">Press Enter to send, Shift+Enter for new line</div>
    </div>
  </div>
</div>
<script>
(function(){
var chat=document.getElementById('chat');
var welcome=document.getElementById('welcome');
var input=document.getElementById('input');
var sendBtn=document.getElementById('sendBtn');
var clearBtn=document.getElementById('clearBtn');
var ws=null;
var currentAssistant=null;
var sessionId=null;
var messageCount=0;
var cwdDisplay=document.getElementById('cwdDisplay');
var WS_URL=(location.protocol==='https:'?'wss:':'ws:')+'//'+location.host+'/ws';
var STORAGE_KEY='chat_history';
var MAX_MESSAGES=100;

function formatTime(ts){
  var d=ts?new Date(ts):new Date();
  return d.getHours().toString().padStart(2,'0')+':'+d.getMinutes().toString().padStart(2,'0');
}

function escapeHtml(s){
  return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}

function renderContent(text){
  var html=escapeHtml(text);
  var BQ=String.fromCharCode(96);
  var re3=new RegExp(BQ+BQ+BQ+'(\\w*)\\n([\\s\\S]*?)'+BQ+BQ+BQ,'g');
  var re1=new RegExp(BQ+'([^'+BQ+']+)'+BQ,'g');
  html=html.replace(re3,function(m,lang,code){
    return '<pre><code class="language-'+(lang||'text')+'">'+code+'</code></pre>';
  });
  html=html.replace(re1,'<code>$1</code>');
  html=html.replace(/\*\*([^*]+)\*\*/g,'<strong>$1</strong>');
  html=html.replace(/\*([^*]+)\*/g,'<em>$1</em>');
  html=html.replace(/\n/g,'<br>');
  return html;
}

// History management
function loadHistory(){
  try{var s=localStorage.getItem(STORAGE_KEY);return s?JSON.parse(s):[];}catch(e){return[];}
}
function saveHistory(messages){
  try{localStorage.setItem(STORAGE_KEY,JSON.stringify(messages.slice(-MAX_MESSAGES)));}catch(e){}
}
function appendToHistory(role,text,timestamp){
  var history=loadHistory();
  history.push({role:role,text:text,ts:timestamp||Date.now()});
  saveHistory(history);
}
function clearHistory(){
  try{localStorage.removeItem(STORAGE_KEY);}catch(e){}
}
function renderHistory(){
  var history=loadHistory();
  if(history.length===0)return;
  if(welcome){welcome.style.display='none';}
  history.forEach(function(m){
    renderMsg(m.role,m.text,m.ts,true);
  });
}
function renderMsg(role,text,ts,skipSave){
  messageCount++;
  var group=document.createElement('div');
  group.className='msg-group '+role;
  var avatar=document.createElement('div');
  avatar.className='msg-avatar';
  avatar.textContent=role==='user'?'👤':'🤖';
  var content=document.createElement('div');
  content.className='msg-content';
  // Wrapper for bubble + copy button positioning
  var bubbleWrap=document.createElement('div');
  bubbleWrap.className='msg-bubble-wrap';
  var bubble=document.createElement('div');
  bubble.className='msg-bubble '+role;
  bubble.innerHTML=renderContent(text);
  bubbleWrap.appendChild(bubble);
  // Add copy button for non-system messages
  if(role!=='system'){
    var copyBtn=document.createElement('button');
    copyBtn.className='copy-btn';
    copyBtn.textContent='Copy';
    copyBtn.setAttribute('data-raw',text);
    copyBtn.onclick=function(e){
      e.stopPropagation();
      var raw=copyBtn.getAttribute('data-raw')||'';
      navigator.clipboard.writeText(raw).then(function(){
        copyBtn.textContent='Copied!';
        copyBtn.classList.add('copied');
        setTimeout(function(){copyBtn.textContent='Copy';copyBtn.classList.remove('copied');},1500);
      }).catch(function(){copyBtn.textContent='Failed';setTimeout(function(){copyBtn.textContent='Copy';},1500);});
    };
    bubbleWrap.appendChild(copyBtn);
  }
  var time=document.createElement('div');
  time.className='msg-time';
  time.textContent=formatTime(ts);
  content.appendChild(bubbleWrap);
  content.appendChild(time);
  group.appendChild(avatar);
  group.appendChild(content);
  chat.appendChild(group);
  chat.scrollTop=chat.scrollHeight;
  return bubble;
}

function addMsg(role,text,raw){
  if(welcome){welcome.style.display='none';}
  var now=Date.now();
  var bubble=renderMsg(role,text,now);
  // Save non-empty, non-system messages to history
  // Assistant messages are saved on stream.end instead
  if(role!=='system' && role!=='assistant' && text){
    appendToHistory(role,text,now);
  }
  return bubble;
}

function addSystemMsg(text){
  var el=document.createElement('div');
  el.className='msg-bubble system';
  el.textContent=text;
  chat.appendChild(el);
  chat.scrollTop=chat.scrollHeight;
}

function showTyping(){
  if(welcome){welcome.style.display='none';}
  var group=document.createElement('div');
  group.className='msg-group assistant';
  group.id='typing-indicator';
  var avatar=document.createElement('div');
  avatar.className='msg-avatar';
  avatar.textContent='🤖';
  var content=document.createElement('div');
  content.className='msg-content';
  var indicator=document.createElement('div');
  indicator.className='typing-indicator';
  indicator.innerHTML='<span></span><span></span><span></span>';
  content.appendChild(indicator);
  group.appendChild(avatar);
  group.appendChild(content);
  chat.appendChild(group);
  chat.scrollTop=chat.scrollHeight;
}

function hideTyping(){
  var el=document.getElementById('typing-indicator');
  if(el){el.remove();}
}

function connect(){
  if(ws){ws.close();ws=null;}
  ws=new WebSocket(WS_URL);
  ws.onopen=function(){
    addSystemMsg('Connected');
  };
  ws.onerror=function(){
  };
  ws.onclose=function(ev){
    addSystemMsg('Disconnected');
  };
  ws.onmessage=function(e){
    var msg;try{msg=JSON.parse(e.data);}catch{return;}
    switch(msg.type){
      case 'session.created':
        sessionId=msg.session_id;
        if(msg.cwd&&cwdDisplay){
          var rel=msg.cwd.split('/').pop()||'.';
          cwdDisplay.textContent='📂 '+rel;
        }
        break;
      case 'cd.ok':
        if(cwdDisplay){cwdDisplay.textContent='📂 '+(msg.display||'.');}
        addSystemMsg('Directory: '+(msg.display||'.'));
        break;
      case 'stream.start':
        hideTyping();
        currentAssistant=addMsg('assistant','');
        currentAssistant.innerHTML='<span class="streaming-dot"></span>';
        break;
      case 'stream.chunk':
        if(currentAssistant){
          var raw='';
          try{
            var parsed=JSON.parse(msg.content);
            if(parsed.type==='assistant'&&parsed.content)raw=parsed.content;
            else if(parsed.type==='result'&&parsed.result)raw=parsed.result;
            else raw=msg.content+'\n';
          }catch{raw=msg.content+'\n';}
          if(currentAssistant.querySelector('.streaming-dot')){
            currentAssistant.innerHTML='';
          }
          currentAssistant.dataset.raw=(currentAssistant.dataset.raw||'')+raw;
          currentAssistant.innerHTML=renderContent(currentAssistant.dataset.raw);
          chat.scrollTop=chat.scrollHeight;
        }
        break;
      case 'stream.end':
        if(currentAssistant){
          currentAssistant.classList.remove('streaming');
          // Save final assistant message to history
          var finalText=currentAssistant.dataset.raw||'';
          if(finalText){
            appendToHistory('assistant',finalText,Date.now());
          }
          currentAssistant=null;
        }
        // Cache Claude session ID for reuse
        if(msg.claude_session_id){
          try{document.cookie='claude_session_id='+msg.claude_session_id+';path=/;max-age=86400';}catch(e){}
        }
        break;
      case 'queued':
        addSystemMsg('Message queued (position: '+msg.position+')');
        break;
      case 'error':
        hideTyping();
        addMsg('error',msg.error,true);
        break;
    }
  };
}

function getCookie(name){
  var v=document.cookie.match('(^|;)\\s*'+name+'\\s*=\\s*([^;]+)');
  return v?v.pop():'';
}

function send(){
  var text=input.value.trim();
  if(!text)return;
  addMsg('user',text,true);
  input.value='';
  autoResize();
  showTyping();
  if(!ws||ws.readyState!==WebSocket.OPEN){
    hideTyping();
    addMsg('error','Not connected to server',true);
    return;
  }
  var resumeId=getCookie('claude_session_id')||'';
  ws.send(JSON.stringify({type:'prompt.send',session_id:sessionId||'',payload:{prompt:text,resume_session_id:resumeId}}));
}

function autoResize(){
  input.style.height='auto';
  input.style.height=Math.min(input.scrollHeight,200)+'px';
}

sendBtn.addEventListener('click',send);
input.addEventListener('keydown',function(e){
  if(e.key==='Enter'&&!e.shiftKey){e.preventDefault();send();}
});
input.addEventListener('input',autoResize);
clearBtn.addEventListener('click',function(){
  chat.innerHTML='';
  messageCount=0;
  sessionId=null;
  currentAssistant=null;
  clearHistory();
  if(welcome){
    chat.appendChild(welcome);
    welcome.style.display='';
  }
});

connect();
renderHistory();
input.focus();
})();
</script>
</body>
</html>`

// StartAdapter launches the Node adapter subprocess.
func (s *Server) StartAdapter() {
	s.adapter.mu.Lock()
	defer s.adapter.mu.Unlock()
	if s.adapter.running {
		return
	}

	// Find node-adapter directory
	adapterDir := findAdapterDir()
	if adapterDir == "" {
		log.Println("[adapter] node-adapter directory not found, chat disabled")
			return
	}

	// Check if npm dependencies are installed
	if _, err := os.Stat(filepath.Join(adapterDir, "node_modules")); os.IsNotExist(err) {
		log.Println("[adapter] installing dependencies...")
		cmd := exec.Command("npm", "install")
		cmd.Dir = adapterDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("[adapter] npm install failed: %v", err)
					return
		}
	}

	cmd := exec.Command("npx", "tsx", "src/index.ts")
	cmd.Dir = adapterDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("ADAPTER_PORT=%d", s.adapter.port),
		fmt.Sprintf("FS_FILES_DIR=%s", s.core.RootDir),
	)

	if err := cmd.Start(); err != nil {
		log.Printf("[adapter] failed to start: %v", err)
			return
	}

	s.adapter.cmd = cmd
	s.adapter.running = true
	log.Printf("[adapter] started on port %d (pid %d)", s.adapter.port, cmd.Process.Pid)

	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("[adapter] exited: %v", err)
				}
		s.adapter.mu.Lock()
		s.adapter.running = false
		s.adapter.mu.Unlock()
	}()
}

// StopAdapter stops the Node adapter subprocess.
func (s *Server) StopAdapter() {
	s.adapter.mu.Lock()
	defer s.adapter.mu.Unlock()
	if !s.adapter.running || s.adapter.cmd == nil || s.adapter.cmd.Process == nil {
		return
	}
	log.Println("[adapter] stopping...")
	// Send SIGINT to allow graceful shutdown
	s.adapter.cmd.Process.Signal(os.Interrupt)
	done := make(chan error, 1)
	go func() { done <- s.adapter.cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			log.Printf("[adapter] exited: %v", err)
		}
	case <-time.After(5 * time.Second):
		log.Println("[adapter] force killing...")
		s.adapter.cmd.Process.Kill()
		<-done
	}
	s.adapter.running = false
	s.adapter.cmd = nil
}

// wsProxy proxies WebSocket connections to the Node adapter.
func (s *Server) wsProxy() http.HandlerFunc {
	backend := fmt.Sprintf("http://localhost:%d", s.adapter.port)
	target, _ := url.Parse(backend)
	proxy := httputil.NewSingleHostReverseProxy(target)

	return func(w http.ResponseWriter, r *http.Request) {
		s.adapter.mu.Lock()
		running := s.adapter.running
		s.adapter.mu.Unlock()
			if !running {
			http.Error(w, "Chat service not available", http.StatusServiceUnavailable)
			return
		}
		proxy.ServeHTTP(w, r)
	}
}

// chatPage serves the chat WebUI.
func (s *Server) chatPage(w http.ResponseWriter, r *http.Request) {
	if !s.hasSession(r) {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	tmpl := template.Must(template.New("chat").Funcs(template.FuncMap{
		"css":     func() template.CSS { return template.CSS(sharedCSS) },
		"themeJS": func() template.JS { return template.JS(themeJS) },
	}).Parse(chatHTML))
	_ = tmpl.Execute(w, nil)
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		cwd, _ := os.Getwd()
		return cwd
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

func findAdapterDir() string {
	base := exeDir()
	candidates := []string{
		filepath.Join(base, "node-adapter"),
		filepath.Join(base, "..", "node-adapter"),
		"../node-adapter",
		"node-adapter",
		"../../node-adapter",
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "package.json")); err == nil {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return ""
}

func textEditable(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".txt", ".log", ".json", ".yaml", ".yml", ".ini", ".java", ".c", ".cc", ".cpp", ".cxx", ".h", ".hpp", ".hh", ".sh", ".toml", ".xml", ".html", ".css", ".js", ".ts", ".py":
		return true
	}
	return false
}

func normalizeSort(sortBy string) string {
	switch sortBy {
	case "time", "size":
		return sortBy
	default:
		return "name"
	}
}

func normalizeOrder(order string) string {
	if order == "desc" {
		return "desc"
	}
	return "asc"
}

func (s *Server) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/", s.requireAuth(s.index))
	mux.HandleFunc("/login", s.login)
	mux.HandleFunc("/logout", s.logout)
	mux.HandleFunc("/help", s.requireAuth(s.help))
	mux.HandleFunc("/chat", s.chatPage)
	mux.HandleFunc("/ws", s.wsProxy())
	mux.HandleFunc("/upload", s.requireAuth(s.upload))
	mux.HandleFunc("/download", s.download)
	mux.HandleFunc("/download/", s.download)
	mux.HandleFunc("/delete", s.requireAuth(s.deleteUI))
	mux.HandleFunc("/delete/", s.requireAuth(s.deleteUI))
	mux.HandleFunc("/api/login", s.apiLogin)
	mux.HandleFunc("/api/token", s.apiToken)
	mux.HandleFunc("/api/list", s.apiList)
	mux.HandleFunc("/api/list-html", s.requireAuth(s.apiListHTML))
	mux.HandleFunc("/api/detail", s.apiDetail)
	mux.HandleFunc("/api/search", s.apiSearch)
	mux.HandleFunc("/view", s.requireAuth(s.viewText))
	mux.HandleFunc("/view/", s.requireAuth(s.viewText))
	mux.HandleFunc("/edit", s.requireAuth(s.editText))
	mux.HandleFunc("/edit/", s.requireAuth(s.editText))
	mux.HandleFunc("/save", s.requireAuth(s.saveText))
	mux.HandleFunc("/api/view", s.requireAuth(s.apiViewText))
	mux.HandleFunc("/api/save", s.requireAuth(s.apiSaveText))
	mux.HandleFunc("/api/delete/", s.requireAuth(s.deleteAPI))
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if the requested path is public
		relPath := r.URL.Query().Get("path")
		if relPath == "" {
			relPath = r.URL.Query().Get("dir")
		}
		if s.core.Access.IsPublic(relPath) {
			next(w, r)
			return
		}
		// Also check if the current directory is public
		if s.core.Access.IsPublic(relPath) || s.isPublicDir(r) {
			next(w, r)
			return
		}

		token, _ := readSession(r)
		if token != "" && s.core.ValidateSession(token) {
			next(w, r)
			return
		}
		if username, password, ok := r.BasicAuth(); ok && username == s.core.Username && password == s.core.Password {
			next(w, r)
			return
		}
		if strings.Contains(r.Header.Get("Accept"), "text/html") {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		writeJSON(w, http.StatusUnauthorized, `{"error":"Unauthorized"}`)
	}
}

// isPublicDir checks if the current directory or any parent is public
func (s *Server) isPublicDir(r *http.Request) bool {
	// Check the referrer or current path
	ref := r.Referer()
	if ref != "" {
		// Extract path from referrer
		if u, err := url.Parse(ref); err == nil {
			dir := u.Query().Get("dir")
			if dir != "" && s.core.Access.IsPublic(dir) {
				return true
			}
		}
	}
	// Check if the request path itself indicates a public directory
	path := r.URL.Path
	if path == "/" || path == "" {
		// Check if root is public
		return s.core.Access.IsPublic("")
	}
	return false
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if token, _ := readSession(r); token != "" && s.core.ValidateSession(token) {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		_ = s.html.login.Execute(w, "")
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, expires, err := s.core.Login(r.FormValue("username"), r.FormValue("password"))
	if err != nil {
		_ = s.html.login.Execute(w, "用户名或密码错误")
		return
	}
	setSession(w, token, expires)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if token, _ := readSession(r); token != "" {
		s.core.Logout(token)
	}
	clearCookie(w, "fs_session")
	clearCookie(w, "fs_download_token")
	http.Redirect(w, r, "/login", http.StatusFound)
}

func (s *Server) help(w http.ResponseWriter, r *http.Request) {
	token, _ := readSession(r)
	downloadToken, err := s.core.DownloadToken(token)
	if err != nil {
		downloadToken = ""
	}
	_ = s.html.help.Execute(w, map[string]string{
		"DownloadToken": downloadToken,
		"Port":          s.port,
		"SrcDir":        findSrcDir(),
	})
}

func findSrcDir() string {
	candidates := []string{".", "src", "../src"}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "go.mod")); err == nil {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return "."
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	dir := r.URL.Query().Get("dir")
	listing, err := s.core.List(dir, r.URL.Query().Get("sort"), r.URL.Query().Get("order"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token, _ := readSession(r)
	downloadToken, err := s.core.DownloadToken(token)
	if err != nil {
		downloadToken = ""
	}
	tree, _ := s.core.Tree()
	msg, ok := readFlash(w, r)
	_ = s.html.main.Execute(w, pageData{
		Items:         listing.Items,
		Tree:          tree,
		CurrentDir:    listing.CurrentDir,
		ParentDir:     listing.ParentDir,
		HasParent:     listing.HasParent,
		Sort:          normalizeSort(r.URL.Query().Get("sort")),
		Order:         normalizeOrder(r.URL.Query().Get("order")),
		NextNameOrder: nextOrder(r.URL.Query().Get("sort"), r.URL.Query().Get("order"), "name"),
		NextTimeOrder: nextOrder(r.URL.Query().Get("sort"), r.URL.Query().Get("order"), "time"),
		NextSizeOrder: nextOrder(r.URL.Query().Get("sort"), r.URL.Query().Get("order"), "size"),
		Msg:           msg,
		Ok:            ok,
		DownloadToken: downloadToken,
	})
}

func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, expires, err := s.core.Login(r.FormValue("username"), r.FormValue("password"))
	if err != nil {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid credentials"})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "session": token, "expires_at": expires})
}

func (s *Server) apiToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, _ := readSession(r)
	downloadToken, err := s.core.DownloadToken(token)
	if err != nil {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid session"})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "download_token": downloadToken})
}

func (s *Server) apiList(w http.ResponseWriter, r *http.Request) {
	if !s.hasSession(r) {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid session"})
		return
	}
	listing, err := s.core.List(r.URL.Query().Get("dir"), r.URL.Query().Get("sort"), r.URL.Query().Get("order"))
	if err != nil {
		writeJSONValue(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "items": listing.Items, "current_dir": listing.CurrentDir})
}

// apiListHTML returns file list as HTML fragment for AJAX loading
func (s *Server) apiListHTML(w http.ResponseWriter, r *http.Request) {
	dir := r.URL.Query().Get("dir")
	sortBy := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	listing, err := s.core.List(dir, sortBy, order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token, _ := readSession(r)
	downloadToken, _ := s.core.DownloadToken(token)

	// Build HTML fragment
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<div class="pathbar"><div>Path: <code>/%s</code></div>`, listing.CurrentDir)
	if listing.HasParent {
		fmt.Fprintf(w, `<a href="#" onclick="loadList('%s','%s','%s');return false;">Up one level</a>`,
			listing.ParentDir, normalizeSort(sortBy), normalizeOrder(order))
	}
	fmt.Fprint(w, `</div>`)
	fmt.Fprint(w, `<section class="panel"><table class="table"><thead><tr>`)
	fmt.Fprintf(w, `<th><a href="#" onclick="loadList('%s','name','%s');return false;">Name</a></th>`,
		listing.CurrentDir, nextOrder(sortBy, order, "name"))
	fmt.Fprintf(w, `<th class="time-cell"><a href="#" onclick="loadList('%s','time','%s');return false;">Modified</a></th>`,
		listing.CurrentDir, nextOrder(sortBy, order, "time"))
	fmt.Fprintf(w, `<th class="size-cell"><a href="#" onclick="loadList('%s','size','%s');return false;">Size</a></th>`,
		listing.CurrentDir, nextOrder(sortBy, order, "size"))
	fmt.Fprint(w, `<th class="action-cell">Actions</th></tr></thead><tbody>`)
	if len(listing.Items) == 0 {
		fmt.Fprint(w, `<tr><td class="empty" colspan="4">No files or directories</td></tr>`)
	}
	for _, item := range listing.Items {
		fmt.Fprint(w, `<tr>`)
		if item.IsDir {
			fmt.Fprintf(w, `<td class="name-cell">📁 <a href="#" onclick="loadList('%s','%s','%s');return false;">%s/</a></td>`,
				item.Path, normalizeSort(sortBy), normalizeOrder(order), item.Name)
			fmt.Fprint(w, `<td class="time-cell">`, item.TimeFmt, `</td><td class="size-cell">-</td>`)
		} else {
			fmt.Fprintf(w, `<td class="name-cell">📄 %s</td>`, item.Name)
			fmt.Fprint(w, `<td class="time-cell">`, item.TimeFmt, `</td><td class="size-cell">`, item.SizeFmt, `</td>`)
			fmt.Fprint(w, `<td class="action-cell">`)
			fmt.Fprintf(w, `<a href="/view?path=%s">View</a>`, item.Path)
			fmt.Fprintf(w, `<a href="/download?path=%s&token=%s">Download</a>`, item.Path, downloadToken)
			fmt.Fprintf(w, `<a class="danger" href="/delete?path=%s&dir=%s" onclick="return confirm('Delete %s?')">Delete</a>`,
				item.Path, listing.CurrentDir, item.Name)
			fmt.Fprint(w, `</td>`)
		}
		fmt.Fprint(w, `</tr>`)
	}
	fmt.Fprint(w, `</tbody></table></section>`)
}

func (s *Server) apiDetail(w http.ResponseWriter, r *http.Request) {
	if !s.hasSession(r) {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid session"})
		return
	}
	item, err := s.core.Detail(r.URL.Query().Get("path"))
	if err != nil {
		writeJSONValue(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "item": item})
}

func (s *Server) apiSearch(w http.ResponseWriter, r *http.Request) {
	if !s.hasSession(r) {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid session"})
		return
	}
	results, err := s.core.Search(r.URL.Query().Get("q"))
	if err != nil {
		writeJSONValue(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "results": results})
}

func (s *Server) viewText(w http.ResponseWriter, r *http.Request) {
	relPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if relPath == "" {
		relPath = strings.TrimPrefix(r.URL.Path, "/view/")
	}
	file, err := s.core.ReadText(relPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	msg, ok := readFlash(w, r)
	_ = s.html.text.Execute(w, textPageData{
		Name:            file.Name,
		Path:            file.Path,
		CurrentDir:      core.ParentRelPath(file.Path),
		ParentDir:       core.ParentRelPath(file.Path),
		HasParent:       core.ParentRelPath(file.Path) != "",
		Content:         file.Content,
		SizeFmt:         file.SizeFmt,
		TimeFmt:         file.TimeFmt,
		LineCount:       file.LineCount,
		Editable:        file.Editable,
		EditMode:        false,
		Language:        languageFor(file.Name),
		ExpectedModTime: file.ModTime.Format(time.RFC3339Nano),
		Msg:             msg,
		Ok:              ok,
	})
}

func (s *Server) editText(w http.ResponseWriter, r *http.Request) {
	relPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if relPath == "" {
		relPath = strings.TrimPrefix(r.URL.Path, "/edit/")
	}
	file, err := s.core.ReadText(relPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !file.Editable {
		http.Error(w, "file type is not editable", http.StatusBadRequest)
		return
	}
	msg, ok := readFlash(w, r)
	_ = s.html.text.Execute(w, textPageData{
		Name:            file.Name,
		Path:            file.Path,
		CurrentDir:      core.ParentRelPath(file.Path),
		ParentDir:       core.ParentRelPath(file.Path),
		HasParent:       core.ParentRelPath(file.Path) != "",
		Content:         file.Content,
		SizeFmt:         file.SizeFmt,
		TimeFmt:         file.TimeFmt,
		LineCount:       file.LineCount,
		Editable:        true,
		EditMode:        true,
		Language:        languageFor(file.Name),
		ExpectedModTime: file.ModTime.Format(time.RFC3339Nano),
		Msg:             msg,
		Ok:              ok,
	})
}

func (s *Server) saveText(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	relPath := r.FormValue("path")
	content := r.FormValue("content")
	expected := time.Time{}
	if v := r.FormValue("expected_mod_time"); v != "" {
		if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
			expected = t
		}
	}
	file, err := s.core.SaveText(relPath, content, expected)
	if err != nil {
		msg := err.Error()
		if strings.Contains(strings.ToLower(msg), "modified by another process") {
			msg = "文件已被其他人修改，请先刷新后再保存"
		}
		setFlash(w, msg, false)
		http.Redirect(w, r, "/edit?path="+url.QueryEscape(relPath), http.StatusFound)
		return
	}
	setFlash(w, "已保存: "+file.Name, true)
	http.Redirect(w, r, "/view?path="+url.QueryEscape(relPath), http.StatusFound)
}

func (s *Server) apiViewText(w http.ResponseWriter, r *http.Request) {
	if !s.hasSession(r) {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid session"})
		return
	}
	file, err := s.core.ReadText(r.URL.Query().Get("path"))
	if err != nil {
		writeJSONValue(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "file": file})
}

func (s *Server) apiSaveText(w http.ResponseWriter, r *http.Request) {
	if !s.hasSession(r) {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid session"})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	file, err := s.core.SaveText(r.FormValue("path"), r.FormValue("content"), time.Time{})
	if err != nil {
		writeJSONValue(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "file": file})
}

func (s *Server) apiUpload(w http.ResponseWriter, r *http.Request) {
	if !s.hasSession(r) {
		writeJSONValue(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid session"})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseMultipartForm(1 << 30); err != nil {
		writeJSONValue(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "upload failed"})
		return
	}
	sources := make([]core.UploadSource, 0, len(r.MultipartForm.File["file"]))
	for _, fh := range r.MultipartForm.File["file"] {
		fileHeader := fh
		sources = append(sources, core.UploadSource{Name: fileHeader.Filename, Open: func() (io.ReadCloser, error) { return fileHeader.Open() }})
	}
	uploaded, err := s.core.Upload(r.URL.Query().Get("dir"), sources)
	if err != nil {
		writeJSONValue(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSONValue(w, http.StatusOK, map[string]any{"ok": true, "uploaded": uploaded})
}

func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dir := r.URL.Query().Get("dir")
	if _, err := s.core.List(dir, "name", "asc"); err != nil {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseMultipartForm(1 << 30); err != nil {
		setFlash(w, "上传失败", false)
		http.Redirect(w, r, "/?dir="+url.QueryEscape(dir), http.StatusFound)
		return
	}
	sources := make([]core.UploadSource, 0, len(r.MultipartForm.File["file"]))
	for _, fh := range r.MultipartForm.File["file"] {
		fileHeader := fh
		sources = append(sources, core.UploadSource{Name: fileHeader.Filename, Open: func() (io.ReadCloser, error) { return fileHeader.Open() }})
	}
	uploaded, err := s.core.Upload(dir, sources)
	if err != nil {
		setFlash(w, "上传失败", false)
	} else if len(uploaded) == 0 {
		setFlash(w, "未选择文件", false)
	} else {
		setFlash(w, "已上传: "+strings.Join(uploaded, ", "), true)
	}
	http.Redirect(w, r, "/?dir="+url.QueryEscape(dir), http.StatusFound)
}

func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	if !s.canDownload(r) {
		writeJSON(w, http.StatusUnauthorized, `{"error":"Unauthorized"}`)
		return
	}
	relPath := r.URL.Query().Get("path")
	if relPath == "" {
		relPath = strings.TrimPrefix(r.URL.Path, "/download/")
	}
	fullPath, err := s.core.DownloadPath(relPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(fullPath)+`"`)
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	http.ServeFile(w, r, fullPath)
}

func (s *Server) deleteUI(w http.ResponseWriter, r *http.Request) {
	if token, _ := readSession(r); token == "" || !s.core.ValidateSession(token) {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	relPath := r.URL.Query().Get("path")
	if relPath == "" {
		relPath = strings.TrimPrefix(r.URL.Path, "/delete/")
	}
	if err := s.core.Delete(relPath); err == nil {
		setFlash(w, "已删除: "+filepath.Base(relPath), true)
	}
	dir := r.URL.Query().Get("dir")
	if dir == "" {
		dir = core.ParentRelPath(relPath)
	}
	http.Redirect(w, r, "/?dir="+url.QueryEscape(dir), http.StatusFound)
}

func (s *Server) deleteAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	relPath := r.URL.Query().Get("path")
	if relPath == "" {
		relPath = strings.TrimPrefix(r.URL.Path, "/api/delete/")
	}
	if err := s.core.Delete(relPath); err != nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, fmt.Sprintf(`{"deleted":%q}`, filepath.Base(relPath)))
}

func (s *Server) canDownload(r *http.Request) bool {
	relPath := r.URL.Query().Get("path")
	if s.core.Access.IsPublic(relPath) {
		return true
	}
	if token, _ := readSession(r); token != "" && s.core.ValidateSession(token) {
		return true
	}
	if username, password, ok := r.BasicAuth(); ok && username == s.core.Username && password == s.core.Password {
		return true
	}
	return s.core.ValidateDownloadToken(r.URL.Query().Get("token"))
}

func setSession(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: "fs_session", Value: token, Path: "/", Expires: expires, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func readSession(r *http.Request) (string, error) {
	c, err := r.Cookie("fs_session")
	if err != nil {
		return "", err
	}
	return c.Value, nil
}

func clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func readFlash(w http.ResponseWriter, r *http.Request) (string, bool) {
	cookie, err := r.Cookie("fs_flash")
	if err != nil {
		return "", false
	}
	clearCookie(w, "fs_flash")
	return cookie.Value, true
}

func setFlash(w http.ResponseWriter, msg string, ok bool) {
	value := msg
	if !ok {
		value = "✖ " + msg
	} else {
		value = "✔ " + msg
	}
	http.SetCookie(w, &http.Cookie{Name: "fs_flash", Value: value, Path: "/", MaxAge: 60, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func nextOrder(currentSort, currentOrder, targetSort string) string {
	if currentSort == targetSort && currentOrder == "asc" {
		return "desc"
	}
	return "asc"
}

func languageFor(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".json":
		return "json"
	case ".go":
		return "go"
	case ".java", ".js", ".ts", ".css", ".html", ".xml":
		return "markup"
	case ".sh", ".bash":
		return "bash"
	case ".md", ".txt", ".log":
		return "text"
	default:
		return "text"
	}
}

func (s *Server) hasSession(r *http.Request) bool {
	token, _ := readSession(r)
	return token != "" && s.core.ValidateSession(token)
}

func writeJSONValue(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
