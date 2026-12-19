package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

type lsResponse struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

func portalHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, portalHTML(cfg))
	}
}

func lsHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "ls", "-la", cfg.BaseDir)
		out, err := cmd.CombinedOutput()
		resp := lsResponse{Output: string(out)}
		if err != nil {
			// if timeout? exec.CommandContext kills on ctx deadline. We set no ctx deadline here; add.
			resp.Error = err.Error()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}

// We'll override lsHandler with timeout version below via init? Instead implement timeout now.
func init() {}

func tmuxSessionsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cmd := exec.Command("tmux", "list-sessions")
		out, err := cmd.CombinedOutput()
		sessions := []string{}
		if err == nil {
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				if line == "" {
					continue
				}
				// session name is before ':'
				name := line
				if idx := strings.Index(line, ":"); idx >= 0 {
					name = line[:idx]
				}
				sessions = append(sessions, name)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"sessions": sessions, "raw": string(out), "error": errString(err)})
	}
}

func killSessionHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		cmd := exec.Command("tmux", "kill-session", "-t", "main")
		out, err := cmd.CombinedOutput()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":      err == nil,
			"output":  string(out),
			"error":   errString(err),
		})
	}
}

func sendKeyHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Key string `json:"key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		tmuxKey := ""
		switch body.Key {
		case "ctrl-c":
			tmuxKey = "C-c"
		case "esc":
			tmuxKey = "Escape"
		case "up":
			tmuxKey = "Up"
		case "down":
			tmuxKey = "Down"
		case "left":
			tmuxKey = "Left"
		case "right":
			tmuxKey = "Right"
		case "enter":
			tmuxKey = "Enter"
		default:
			http.Error(w, "unknown key", http.StatusBadRequest)
			return
		}
		cmd := exec.Command("tmux", "send-keys", "-t", "main", tmuxKey)
		out, err := cmd.CombinedOutput()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":     err == nil,
			"output": string(out),
			"error":  errString(err),
		})
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func portalHTML(cfg Config) string {
	html := `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>Go + ttyd Mobile Web Terminal</title>
<style>
*{box-sizing:border-box}
html,body{height:100%;margin:0}
body{overflow:hidden;overscroll-behavior:none;background:#0a0d16;color:#e6e9f2;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;user-select:none;-webkit-user-select:none}
#termFrame{position:fixed;left:0;top:0;width:100%;height:calc(100dvh - 52px);border:0;background:#000;z-index:0}
.fab-stack{position:fixed;right:max(12px,env(safe-area-inset-right));bottom:calc(52px + max(16px,env(safe-area-inset-bottom)));display:flex;flex-direction:column;gap:10px;z-index:20}
.fab{width:44px;height:44px;border-radius:50%;background:#1f2747;border:1px solid #3a4a8a;color:#e6e9f2;display:flex;align-items:center;justify-content:center;font-size:16px;cursor:pointer;box-shadow:0 2px 8px rgba(0,0,0,.4);padding:0}
.fab:hover{background:#263060}
.keybar{position:fixed;left:0;right:0;bottom:0;min-height:52px;padding:8px 12px calc(8px + env(safe-area-inset-bottom));background:#11162a;border-top:1px solid #1f2747;display:flex;gap:6px;z-index:20;align-items:center;justify-content:center;flex-wrap:nowrap;overflow-x:auto}
.keybar button{height:36px;padding:0 10px;border-radius:8px;background:#1f2747;border:1px solid #3a4a8a;color:#e6e9f2;font-size:12px;cursor:pointer}
.fab.active{background:#5b8cff;border-color:#5b8cff}
.drawer{position:fixed;left:0;bottom:0;right:0;max-height:60dvh;background:#11162a;border:1px solid #1f2747;border-radius:12px 12px 0 0;padding:12px;padding-bottom:calc(64px + env(safe-area-inset-bottom));transform:translateY(100%);transition:transform .25s ease;z-index:15;overflow-y:auto;overflow-x:hidden;box-shadow:0 -4px 16px rgba(0,0,0,.4);user-select:text;-webkit-user-select:text}
.drawer.open{transform:translateY(0)}
.backdrop{position:fixed;inset:0;background:rgba(0,0,0,.25);z-index:14;display:none}
.backdrop.open{display:block}
.hidden-ui .fab-stack{display:none}
.menu-btn{position:fixed;right:max(12px,env(safe-area-inset-right));bottom:calc(52px + max(16px,env(safe-area-inset-bottom)));height:44px;padding:0 12px;border-radius:8px;background:#1f2747;border:1px solid #3a4a8a;color:#e6e9f2;display:none;align-items:center;justify-content:center;font-size:14px;cursor:pointer;z-index:20}
.hidden-ui .menu-btn{display:flex}
.panel{display:none}
.panel.active{display:block}
.panel h3{font-size:13px;margin:0 0 8px;color:#8a92ad;text-transform:uppercase;letter-spacing:.04em}
.status-row{display:flex;justify-content:space-between;padding:6px 0;font-size:12px;border-bottom:1px solid #1f2747}
textarea{width:100%;height:160px;background:#050812;color:#c8d3ff;border:1px solid #1f2747;border-radius:8px;padding:8px;font-family:Consolas,monospace;font-size:12px;resize:vertical}
.setup label{display:block;font-size:11px;color:#8a92ad;margin:8px 0 2px}
.setup input{width:100%;padding:6px;background:#050812;color:#c8d3ff;border:1px solid #1f2747;border-radius:6px;font-size:12px}
.row{display:flex;gap:8px;margin-top:8px;flex-wrap:wrap}
.codex-actions{position:sticky;bottom:64px;background:#11162a;padding:8px 0;z-index:5}
.row button{padding:6px 10px;border:1px solid #1f2747;border-radius:6px;background:#1f2747;color:#e6e9f2;cursor:pointer;font-size:12px}
.row button:hover{background:#263060}
.note{font-size:11px;color:#8a92ad;margin-top:6px}
</style>
</head>
<body>
<iframe id="termFrame" src="/terminal/" allow="clipboard-read;clipboard-write" allowfullscreen></iframe>

<div class="fab-stack" id="fabStack">
  <button class="fab" data-panel="terminal" title="Terminal">&gt;_</button>
  <button class="fab" data-panel="status" title="Status">~</button>
  <button class="fab" data-panel="notes" title="Catatan">&#8801;</button>
  <button class="fab" data-panel="setup" title="Setup">&#9881;</button>
  <button class="fab" data-panel="chat" title="Chat">&#128172;</button>
  <button class="fab" data-panel="codex" title="Codex">C</button>
  <button class="fab" id="hideBtn" title="Hide UI">&#10005;</button>
</div>

<button class="menu-btn" id="menuBtn">&#9776; Menu</button>

<div class="keybar" id="keybar">
  <button data-key="ctrl-c">Ctrl-C</button>
  <button data-key="esc">Esc</button>
  <button data-key="up">↑</button>
  <button data-key="down">↓</button>
  <button data-key="left">←</button>
  <button data-key="right">→</button>
  <button data-key="enter">Enter</button>
</div>

<div class="backdrop" id="backdrop"></div>
<div class="drawer" id="drawer">
  <div style="display:flex;justify-content:flex-end;margin-bottom:8px"><button id="showUiBtn" style="padding:4px 8px;border:1px solid #1f2747;border-radius:6px;background:#1f2747;color:#e6e9f2;cursor:pointer;font-size:12px">Tampilkan UI</button></div>
  <div class="panel" id="panelTerminal">
    <h3>Terminal</h3>
    <p class="note">Sesi ttyd aktif di belakang. Gunakan ikon untuk menampilkan panel lain.</p>
    <div class="row"><button id="killSession">Hapus sesi tty</button></div>
  </div>
  <div class="panel" id="panelStatus">
    <h3>Status Proxy</h3>
    <div class="status-row"><span>Backend</span><span id="statusBackend">127.0.0.1:__PORT__</span></div>
    <div class="status-row"><span>Path</span><span id="statusPath">/terminal/</span></div>
    <div class="status-row"><span>Mode</span><span>Mobile (100dvh)</span></div>
  </div>
  <div class="panel" id="panelNotes">
    <h3>Catatan Cepat</h3>
    <textarea id="notes" placeholder="Snippet perintah bash/CLI..."></textarea>
  </div>
  <div class="panel setup" id="panelSetup">
    <h3>Setup</h3>
    <label>URL iframe terminal</label>
    <input id="setupUrl" type="text">
    <label>Label backend</label>
    <input id="setupLabel" type="text">
    <div class="row">
      <button id="reloadFrame">Reload iframe</button>
      <button id="resetSetup">Reset default</button>
    </div>
  </div>
  <div class="panel" id="panelCodex">
    <h3>Codex (MD / GitHub / Keperluan)</h3>
    <p class="note">Skema: codex · Tabel: items</p>
    <input id="cxTitle" placeholder="Judul" style="width:100%;padding:6px;background:#050812;color:#c8d3ff;border:1px solid #1f2747;border-radius:6px;font-size:12px;margin-bottom:4px">
    <input id="cxGithub" placeholder="Alamat GitHub" style="width:100%;padding:6px;background:#050812;color:#c8d3ff;border:1px solid #1f2747;border-radius:6px;font-size:12px;margin-bottom:4px">
    <input id="cxPurpose" placeholder="Keperluan coding" style="width:100%;padding:6px;background:#050812;color:#c8d3ff;border:1px solid #1f2747;border-radius:6px;font-size:12px;margin-bottom:4px">
    <input id="cxTags" placeholder="Tags: html,go,esp32" style="width:100%;padding:6px;background:#050812;color:#c8d3ff;border:1px solid #1f2747;border-radius:6px;font-size:12px;margin-bottom:4px">
    <textarea id="cxContent" style="height:120px" placeholder="Markdown..."></textarea>
    <div class="row codex-actions"><button id="cxSave">Simpan</button><button id="cxNew">Tambah</button></div>
    <div id="cxList" style="margin-top:8px"></div>
  </div>
  <div class="panel" id="panelChat">
    <h3>Chat AI</h3>
    <select id="modelSelect" style="width:100%;padding:6px;background:#050812;color:#c8d3ff;border:1px solid #1f2747;border-radius:6px;font-size:12px"></select>
    <div id="chatLog" style="height:140px;overflow:auto;background:#050812;padding:6px;border:1px solid #1f2747;border-radius:6px;margin:8px 0;font-size:12px"></div>
    <textarea id="chatInput" style="height:60px" placeholder="Tanya..."></textarea>
    <div class="row"><button id="sendChat">Kirim</button></div>
  </div>
</div>

<script>
const frame=document.getElementById('termFrame');
const drawer=document.getElementById('drawer');
const panels={terminal:'panelTerminal',status:'panelStatus',notes:'panelNotes',setup:'panelSetup',chat:'panelChat',codex:'panelCodex'};
function openPanel(name){
  drawer.classList.add('open');
  backdrop.classList.add('open');
  Object.values(panels).forEach(function(id){document.getElementById(id).classList.remove('active');});
  document.getElementById(panels[name]).classList.add('active');
  if(name==='notes') loadNotes();
  if(name==='setup') loadSetup();
  if(name==='chat') loadModels();
  if(name==='codex') loadCodex();
}
const backdrop=document.getElementById('backdrop');
function closeDrawer(){drawer.classList.remove('open');backdrop.classList.remove('open');}
let currentPanel=null;
function togglePanel(name){
  if(name==='terminal'){closeDrawer();currentPanel=null;setActive('');return;}
  if(currentPanel===name && drawer.classList.contains('open')){closeDrawer();currentPanel=null;setActive('');}
  else{openPanel(name);currentPanel=name;setActive(name);}
}
function setActive(name){
  document.querySelectorAll('.fab[data-panel]').forEach(function(b){b.classList.remove('active');});
  if(name){var btn=document.querySelector('.fab[data-panel="'+name+'"]');if(btn)btn.classList.add('active');}
}
document.getElementById('hideBtn').addEventListener('click',function(){document.body.classList.add('hidden-ui');closeDrawer();currentPanel=null;setActive('');});
document.getElementById('menuBtn').addEventListener('click',function(){openPanel('chat');currentPanel='chat';setActive('chat');});
document.getElementById('showUiBtn').addEventListener('click',function(){document.body.classList.remove('hidden-ui');closeDrawer();currentPanel=null;setActive('');});
backdrop.addEventListener('click',function(){closeDrawer();currentPanel=null;setActive('');});
document.querySelectorAll('#keybar button').forEach(function(b){b.addEventListener('click',async function(){try{await fetch('/api/send-key',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({key:b.dataset.key})});}catch(e){}});});
document.getElementById('killSession').addEventListener('click',async function(){try{await fetch('/api/kill-session',{method:'POST'});}catch(e){}frame.src='/terminal/';});

document.querySelectorAll('.fab[data-panel]').forEach(function(b){
  b.addEventListener('click',function(){togglePanel(b.dataset.panel);});
});

const notesEl=document.getElementById('notes');
function loadNotes(){notesEl.value=localStorage.getItem('go_ttyd_quick_notes')||'';}
notesEl.addEventListener('input',function(){localStorage.setItem('go_ttyd_quick_notes',notesEl.value);});

const setupUrl=document.getElementById('setupUrl');
const setupLabel=document.getElementById('setupLabel');
function syncStatusAndSetup(){
  var url=localStorage.getItem('go_ttyd_term_url')||'/terminal/';
  var label=localStorage.getItem('go_ttyd_backend_label')||'127.0.0.1:__PORT__';
  setupUrl.value=url;
  setupLabel.value=label;
  var sb=document.getElementById('statusBackend');
  if(sb) sb.textContent=label;
  var sp=document.getElementById('statusPath');
  if(sp) sp.textContent=url;
}
function loadSetup(){
  syncStatusAndSetup();
}
document.getElementById('reloadFrame').addEventListener('click',function(){
  frame.src=setupUrl.value||'/terminal/';
  localStorage.setItem('go_ttyd_term_url',setupUrl.value);
  syncStatusAndSetup();
});
document.getElementById('resetSetup').addEventListener('click',function(){
  localStorage.removeItem('go_ttyd_term_url');
  localStorage.removeItem('go_ttyd_backend_label');
  loadSetup();
  frame.src='/terminal/';
  syncStatusAndSetup();
});
setupUrl.addEventListener('change',function(){localStorage.setItem('go_ttyd_term_url',setupUrl.value);syncStatusAndSetup();});
setupLabel.addEventListener('change',function(){localStorage.setItem('go_ttyd_backend_label',setupLabel.value);syncStatusAndSetup();});

const chatLog=document.getElementById('chatLog');
const chatInput=document.getElementById('chatInput');
const modelSelect=document.getElementById('modelSelect');
let chatMessages=[];
function escapeHtml(s){return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');}
function appendChat(role,text){const div=document.createElement('div');div.innerHTML='<b>'+role+':</b> '+escapeHtml(text);chatLog.appendChild(div);chatLog.scrollTop=chatLog.scrollHeight;}
async function loadModels(){if(modelSelect.options.length) return;try{const r=await fetch('/api/models');const text=await r.text();let d={};try{d=JSON.parse(text);}catch(e){appendChat('AI','Error: '+text);return;} (d.models||[]).forEach(function(m){const o=document.createElement('option');o.value=m.id;o.textContent=m.name||m.id;modelSelect.appendChild(o);});}catch(e){}}
document.getElementById('sendChat').addEventListener('click',async function(){const text=chatInput.value.trim();if(!text)return;appendChat('You',text);chatMessages.push({role:'user',content:text});chatInput.value='';await loadModels();try{const r=await fetch('/api/chat',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({model:modelSelect.value,messages:chatMessages})});const text=await r.text();let data={};try{data=JSON.parse(text);}catch(e){appendChat('AI','Error: '+text);return;}const errMsg=data.error?(data.error.message||JSON.stringify(data.error)):'No response';
const reply=data.choices&&data.choices[0]&&data.choices[0].message&&data.choices[0].message.content?data.choices[0].message.content:errMsg;appendChat('AI',reply);chatMessages.push({role:'assistant',content:reply});}catch(e){appendChat('AI','Error: '+e.message);}});
let codexItems=[];let codexEditing=null;
async function loadCodex(){try{const r=await fetch('/api/codex');const d=await r.json();codexItems=d.items||[];const list=document.getElementById('cxList');list.innerHTML='';codexItems.forEach(function(it){const div=document.createElement('div');div.style.borderBottom='1px solid #1f2747';div.style.padding='6px 0';div.innerHTML='<b>'+escapeHtml(it.title)+'</b><br><span style="color:#8a92ad">'+escapeHtml(it.github_url)+'</span><br><span style="color:#8a92ad">'+escapeHtml(it.purpose)+'</span><br><span style="color:#5b8cff">'+escapeHtml((it.tags||[]).join(', '))+'</span><div class="row"><button class="cxEdit" data-id="'+it.id+'">Edit</button><button class="cxDel" data-id="'+it.id+'">Hapus</button></div>';list.appendChild(div);});list.querySelectorAll('.cxEdit').forEach(function(b){b.addEventListener('click',function(){const id=parseInt(b.dataset.id);const it=codexItems.find(function(x){return x.id===id;});if(!it)return;codexEditing=id;      document.getElementById('cxTitle').value=it.title;
      document.getElementById('cxGithub').value=it.github_url;
      document.getElementById('cxPurpose').value=it.purpose;
      document.getElementById('cxTags').value=(it.tags||[]).join(',');
      document.getElementById('cxContent').value=it.content;});});list.querySelectorAll('.cxDel').forEach(function(b){b.addEventListener('click',async function(){const id=parseInt(b.dataset.id);await fetch('/api/codex/'+id,{method:'DELETE'});await loadCodex();});});}catch(e){}}
document.getElementById('cxSave').addEventListener('click',async function(){const payload={title:document.getElementById('cxTitle').value,github_url:document.getElementById('cxGithub').value,purpose:document.getElementById('cxPurpose').value,tags:document.getElementById('cxTags').value.split(',').map(function(s){return s.trim();}).filter(function(s){return s;}),content:document.getElementById('cxContent').value};const url=codexEditing?('/api/codex/'+codexEditing):'/api/codex';const method=codexEditing?'PUT':'POST';try{const r=await fetch(url,{method:method,headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});const text=await r.text();let data={};try{data=JSON.parse(text);}catch(e){}if(!r.ok){alert('Gagal simpan: '+(data.error?(data.error.message||JSON.stringify(data.error)):text));return;}if(!codexEditing && data.id){codexEditing=data.id;}await loadCodex();}catch(e){alert('Gagal simpan: '+e.message);}});
document.getElementById('cxNew').addEventListener('click',function(){codexEditing=null;document.getElementById('cxTitle').value='';
  document.getElementById('cxGithub').value='';
  document.getElementById('cxPurpose').value='';
  document.getElementById('cxTags').value='';
  document.getElementById('cxContent').value='';
});
const savedUrl=localStorage.getItem('go_ttyd_term_url');
if(savedUrl) frame.src=savedUrl;
syncStatusAndSetup();
</script>
</body>
</html>`
	html = strings.Replace(html, "__PORT__", cfg.TTYDPort, -1)
	return html
}

// modelsHandler returns free models from OpenRouter.
func modelsHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		client := &http.Client{Timeout: 20 * time.Second}
		modelsURL := "https://ai-gateway.vercel.sh/v1/models"
		if cfg.OpenRouterKey != "" {
			modelsURL = "https://openrouter.ai/api/v1/models"
		}
		req, err := http.NewRequest("GET", modelsURL, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if cfg.OpenRouterKey != "" {
			req.Header.Set("Authorization", "Bearer "+cfg.OpenRouterKey)
		} else if cfg.AIGatewayKey != "" {
			req.Header.Set("Authorization", "Bearer "+cfg.AIGatewayKey)
		}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		var data map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		// filter free models
		free := []map[string]any{}
		if arr, ok := data["data"].([]any); ok {
			for _, m := range arr {
				mm, ok := m.(map[string]any)
				if !ok {
					continue
				}
				pricing, _ := mm["pricing"].(map[string]any)
				promptPrice, _ := pricing["prompt"].(string)
				complPrice, _ := pricing["completion"].(string)
				// free if both prices are "0" or 0
				isFree := (promptPrice == "0" || promptPrice == "0.0" || promptPrice == "") &&
					(complPrice == "0" || complPrice == "0.0" || complPrice == "")
				// also handle numeric 0
				if pp, ok := pricing["prompt"].(float64); ok && pp != 0 {
					isFree = false
				}
				if cp, ok := pricing["completion"].(float64); ok && cp != 0 {
					isFree = false
				}
				if isFree {
					free = append(free, map[string]any{
						"id":   mm["id"],
						"name": mm["name"],
					})
				}
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"models": free})
	}
}

// chatHandler proxies a chat request to OpenRouter.
func chatHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		apiKey := cfg.AIGatewayKey
		chatURL := "https://ai-gateway.vercel.sh/v1/chat/completions"
		if cfg.OpenRouterKey != "" {
			apiKey = cfg.OpenRouterKey
			chatURL = "https://openrouter.ai/api/v1/chat/completions"
		}
		if apiKey == "" {
			http.Error(w, "No AI API key set", http.StatusServiceUnavailable)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		b, _ := json.Marshal(body)
		client := &http.Client{Timeout: 90 * time.Second}
		req, err := http.NewRequest("POST", chatURL, bytes.NewReader(b))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("HTTP-Referer", "http://localhost")
		req.Header.Set("X-Title", "Chromebook Portal")
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}
