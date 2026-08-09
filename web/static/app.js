async function api(path, opts){
  const res = await fetch(path, opts);
  const text = await res.text();
  let data; try{ data = JSON.parse(text);}catch{ data = {error:text}; }
  if(!res.ok) throw new Error(data.error || text || res.statusText);
  return data;
}
function add(role, text){
  const el = document.createElement('div');
  el.className = 'msg ' + role;
  el.textContent = text;
  log.appendChild(el);
  log.scrollTop = log.scrollHeight;
}
const log = document.getElementById('log');
const model = document.getElementById('model');
const status = document.getElementById('status');
async function refresh(){
  const st = await api('/api/status');
  status.textContent = 'RAG ' + st.chunks + ' chunks' + (st.hasDump ? ' · dump ok' : ' · dump 없음');
  const m = await api('/api/models');
  model.innerHTML = '';
  (m.models||[]).forEach(name=>{
    const o = document.createElement('option');
    o.value = name; o.textContent = name; model.appendChild(o);
  });
}
document.getElementById('btnRebuild').onclick = async ()=>{
  status.textContent = '인덱싱 중…';
  try{
    const r = await api('/api/rag/rebuild', {method:'POST'});
    status.textContent = 'RAG ' + r.chunks + ' chunks';
    add('bot', 'RAG 재구성 완료 (' + r.chunks + ' chunks)');
  }catch(e){ add('bot', '오류: ' + e.message); }
};
document.getElementById('form').onsubmit = async (e)=>{
  e.preventDefault();
  const input = document.getElementById('input');
  const msg = input.value.trim();
  if(!msg) return;
  input.value = '';
  add('user', msg);
  try{
    const r = await api('/api/chat', {
      method:'POST',
      headers:{'Content-Type':'application/json'},
      body: JSON.stringify({message: msg, model: model.value})
    });
    add('bot', r.answer || '(empty)');
  }catch(err){ add('bot', '오류: ' + err.message); }
};
refresh().catch(e=> status.textContent = e.message);
