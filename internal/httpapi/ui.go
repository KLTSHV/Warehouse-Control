package httpapi

const uiHTML = `<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width,initial-scale=1"/>
  <title>WarehouseControl</title>
  <style>
    body{font-family:system-ui,-apple-system,Segoe UI,Roboto,Arial,sans-serif;max-width:1200px;margin:24px auto;padding:0 12px;line-height:1.3}
    input,select,button{font:inherit;padding:8px}
    table{border-collapse:collapse;width:100%}
    th,td{border-bottom:1px solid #ddd;padding:8px;text-align:left;vertical-align:top}
    .row{display:flex;gap:10px;flex-wrap:wrap;align-items:flex-end}
    .card{border:1px solid #ddd;border-radius:10px;padding:12px;margin-bottom:14px}
    small{color:#555}
    .danger{color:#b00020}
    .ok{color:#0a7a0a}
    .mono{font-family:ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace}
  </style>
</head>
<body>
  <h1>WarehouseControl</h1>

  <div class="card">
    <h2>Логин (JWT)</h2>
    <div class="row">
      <label>Role<br>
        <select id="role">
          <option value="admin">admin</option>
          <option value="manager" selected>manager</option>
          <option value="viewer">viewer</option>
        </select>
      </label>
      <label>Name (actor)<br><input id="name" placeholder="e.g. ivan"></label>
      <button id="loginBtn">Login</button>
      <span id="loginStatus"></span>
    </div>
    <p><small>JWT хранится в localStorage. Роль проверяется сервером на каждом запросе.</small></p>
  </div>

  <div class="card">
    <h2>Items</h2>

    <div class="row">
      <button id="refreshBtn">Refresh</button>
      <span id="roleInfo" class="mono"></span>
      <span id="err" class="danger"></span>
    </div>

    <h3>Создать / Обновить</h3>
    <form id="itemForm">
      <div class="row">
        <input id="itemId" placeholder="id (empty = create)" style="min-width:260px">
        <input id="sku" placeholder="sku" required>
        <input id="iname" placeholder="name" required style="min-width:220px">
        <input id="qty" type="number" min="0" placeholder="quantity" required>
        <input id="loc" placeholder="location" required>
        <input id="price" type="number" min="0" placeholder="price_rubles" required>
        <button type="submit" id="saveBtn">Save</button>
      </div>
      <p><small>manager может create/update, admin может всё, viewer только смотреть.</small></p>
    </form>

    <table>
      <thead>
        <tr>
          <th>sku</th><th>name</th><th>qty</th><th>location</th><th>price_rubles</th><th>id</th><th>actions</th>
        </tr>
      </thead>
      <tbody id="itemsBody"></tbody>
    </table>
  </div>

  <div class="card">
    <h2>History (selected item)</h2>
    <div class="row">
      <input id="histItemId" placeholder="item id" style="min-width:320px">
      <label>from<br><input id="hfrom" type="datetime-local"></label>
      <label>to<br><input id="hto" type="datetime-local"></label>
      <input id="hactor" placeholder="actor filter">
      <select id="haction">
        <option value="">any action</option>
        <option value="INSERT">INSERT</option>
        <option value="UPDATE">UPDATE</option>
        <option value="DELETE">DELETE</option>
      </select>
      <button id="loadHistBtn">Load history</button>
      <a id="csvLink" href="#" target="_blank">Export CSV</a>
    </div>
    <table>
      <thead>
        <tr>
          <th>changed_at</th><th>action</th><th>actor</th><th>old</th><th>new</th>
        </tr>
      </thead>
      <tbody id="histBody"></tbody>
    </table>
  </div>

<script>
function qs(id){ return document.getElementById(id); }
function esc(s){
  return String(s)
    .replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
    .replaceAll('"','&quot;').replaceAll("'",'&#39;');
}

function getToken(){ return localStorage.getItem('jwt') || ''; }
function setToken(t){ localStorage.setItem('jwt', t); }

function authHeaders(){
  const t = getToken();
  return t ? {'Authorization':'Bearer ' + t, 'Content-Type':'application/json'} : {'Content-Type':'application/json'};
}

function roleBadge(){
  const role = localStorage.getItem('role') || '';
  const name = localStorage.getItem('name') || '';
  return name ? (name + ' [' + role + ']') : ('[' + role + ']');
}

async function login(){
  qs('loginStatus').textContent = '';
  const role = qs('role').value;
  const name = qs('name').value || role;

  const res = await fetch('/auth/login', {
    method:'POST',
    headers:{'Content-Type':'application/json'},
    body: JSON.stringify({role: role, name: name})
  });
  const j = await res.json().catch(()=>({error:'bad response'}));
  if(!res.ok){
    qs('loginStatus').textContent = j.error || 'login error';
    qs('loginStatus').className = 'danger';
    return;
  }
  setToken(j.token);
  localStorage.setItem('role', j.role);
  localStorage.setItem('name', j.name);

  qs('loginStatus').textContent = 'OK';
  qs('loginStatus').className = 'ok';
  qs('roleInfo').textContent = roleBadge();
  await refresh();
}

async function refresh(){
  qs('err').textContent = '';
  qs('roleInfo').textContent = roleBadge();

  const res = await fetch('/items', { headers: authHeaders() });
  const j = await res.json().catch(()=>({error:'bad response'}));
  if(!res.ok){
    qs('err').textContent = j.error || 'load error';
    return;
  }

  const tbody = qs('itemsBody');
  tbody.innerHTML = '';
  for(const it of j){
    const tr = document.createElement('tr');
    tr.innerHTML =
      '<td>' + esc(it.sku) + '</td>' +
      '<td>' + esc(it.name) + '</td>' +
      '<td>' + esc(it.quantity) + '</td>' +
      '<td>' + esc(it.location) + '</td>' +
      '<td>' + esc(it.price_rubles) + '</td>' +
      '<td><small class="mono">' + esc(it.id) + '</small></td>' +
      '<td>' +
        '<button data-edit="' + esc(it.id) + '">edit</button> ' +
        '<button data-del="' + esc(it.id) + '">delete</button> ' +
        '<button data-hist="' + esc(it.id) + '">history</button>' +
      '</td>';
    tbody.appendChild(tr);
  }

  tbody.querySelectorAll('button[data-edit]').forEach(btn=>{
    btn.addEventListener('click', ()=>{
      const id = btn.getAttribute('data-edit');
      const row = btn.closest('tr').children;
      qs('itemId').value = id;
      qs('sku').value = row[0].textContent;
      qs('iname').value = row[1].textContent;
      qs('qty').value = row[2].textContent;
      qs('loc').value = row[3].textContent;
      qs('price').value = row[4].textContent;
    });
  });

  tbody.querySelectorAll('button[data-del]').forEach(btn=>{
    btn.addEventListener('click', async ()=>{
      const id = btn.getAttribute('data-del');
      if(!confirm('Delete item?')) return;
      const res = await fetch('/items/' + encodeURIComponent(id), { method:'DELETE', headers: authHeaders() });
      if(res.status !== 204){
        const j = await res.json().catch(()=>({error:'delete error'}));
        alert(j.error || 'delete error');
      }
      refresh();
    });
  });

  tbody.querySelectorAll('button[data-hist]').forEach(btn=>{
    btn.addEventListener('click', async ()=>{
      const id = btn.getAttribute('data-hist');
      qs('histItemId').value = id;
      await loadHistory();
    });
  });
}

async function saveItem(e){
  e.preventDefault();
  qs('err').textContent = '';

  const id = qs('itemId').value.trim();
  const payload = {
    sku: qs('sku').value,
    name: qs('iname').value,
    quantity: parseInt(qs('qty').value || '0', 10),
    location: qs('loc').value,
    price_rubles: parseInt(qs('price').value || '0', 10)
  };

  const url = id ? ('/items/' + encodeURIComponent(id)) : '/items';
  const method = id ? 'PUT' : 'POST';

  const res = await fetch(url, { method: method, headers: authHeaders(), body: JSON.stringify(payload) });
  const j = await res.json().catch(()=>({error:'bad response'}));
  if(!res.ok){
    qs('err').textContent = j.error || 'save error';
    return;
  }
  qs('itemId').value = '';
  await refresh();
}

function buildHistQuery(){
  const p = new URLSearchParams();
  const from = qs('hfrom').value;
  const to = qs('hto').value;
  const actor = qs('hactor').value.trim();
  const action = qs('haction').value;

  if(from) p.set('from', new Date(from).toISOString());
  if(to) p.set('to', new Date(to).toISOString());
  if(actor) p.set('actor', actor);
  if(action) p.set('action', action);
  return p.toString();
}

async function loadHistory(){
  qs('err').textContent = '';
  const itemId = qs('histItemId').value.trim();
  if(!itemId){
    qs('err').textContent = 'set item id for history';
    return;
  }

  const q = buildHistQuery();
  const url = '/items/' + encodeURIComponent(itemId) + '/history' + (q ? ('?' + q) : '');
  const res = await fetch(url, { headers: authHeaders() });
  const j = await res.json().catch(()=>({error:'bad response'}));
  if(!res.ok){
    qs('err').textContent = j.error || 'history error';
    return;
  }

  const csvUrl = '/items/' + encodeURIComponent(itemId) + '/history.csv' + (q ? ('?' + q) : '');
  qs('csvLink').href = csvUrl;

  const tbody = qs('histBody');
  tbody.innerHTML = '';
  for(const h of j){
    const oldS = h.old_data ? JSON.stringify(h.old_data) : '';
    const newS = h.new_data ? JSON.stringify(h.new_data) : '';
    const tr = document.createElement('tr');
    tr.innerHTML =
      '<td><small>' + esc(h.changed_at) + '</small></td>' +
      '<td>' + esc(h.action) + '</td>' +
      '<td><small>' + esc(h.changed_by) + '</small></td>' +
      '<td><small class="mono">' + esc(oldS) + '</small></td>' +
      '<td><small class="mono">' + esc(newS) + '</small></td>';
    tbody.appendChild(tr);
  }
}

qs('loginBtn').addEventListener('click', login);
qs('refreshBtn').addEventListener('click', refresh);
qs('itemForm').addEventListener('submit', saveItem);
qs('loadHistBtn').addEventListener('click', loadHistory);

qs('roleInfo').textContent = roleBadge();
</script>
</body>
</html>`
