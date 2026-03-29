'use strict';

let currentUserId   = null;
let currentUserRole = null;
let currentCandidateId = null;
let debounceTimer = null;

const STATUS_LABELS = { new:'Новый', interview:'Интервью', offer:'Оффер', hired:'Нанят', rejected:'Отказ' };
const STATUS_ORDER  = ['new','interview','offer','hired','rejected'];

function apiHeaders() {
    const h = { 'Content-Type': 'application/json' };
    if (currentUserId) h['X-User-Id'] = currentUserId;
    return h;
}
async function api(method, path, body) {
    const opts = { method, headers: apiHeaders() };
    if (body) opts.body = JSON.stringify(body);
    return fetch('/api' + path, opts);
}

function debouncedLoad() {
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(loadCandidates, 350);
}

function showPage(name) {
    ['login','candidates','addCandidate','candidateDetail'].forEach(p => {
        document.getElementById(p + 'Page').classList.add('hidden');
    });
    document.getElementById(name + 'Page').classList.remove('hidden');
    if (name === 'candidates') loadCandidates();
}

async function init() {
    try {
        const res = await fetch('/api/users');
        if (!res.ok) throw new Error();
        const users = await res.json();
        const select = document.getElementById('userSelect');
        select.innerHTML = '<option value="">Выберите пользователя...</option>';
        users.forEach(u => {
            const opt = document.createElement('option');
            opt.value = u.id;
            opt.dataset.role = u.role;
            opt.textContent = `${u.name} (${u.role})`;
            select.appendChild(opt);
        });
    } catch {
        document.getElementById('userSelect').innerHTML = '<option value="">Ошибка загрузки</option>';
    }
}

function handleLogin() {
    const select = document.getElementById('userSelect');
    const errEl  = document.getElementById('loginError');
    if (!select.value) {
        errEl.textContent = 'Выберите пользователя';
        errEl.classList.remove('hidden');
        return;
    }
    errEl.classList.add('hidden');
    currentUserId   = select.value;
    currentUserRole = select.options[select.selectedIndex].dataset.role;
    document.getElementById('headerUser').textContent = select.options[select.selectedIndex].textContent;
    document.getElementById('mainNav').style.display = 'block';
    if (currentUserRole === 'hr' || currentUserRole === 'admin') {
        document.getElementById('btnAddCandidate').classList.remove('hidden');
    }
    showPage('candidates');
}

function setCandidateState(state) {
    ['stateLoading','stateEmpty','stateError','candidatesTable'].forEach(id => {
        document.getElementById(id).classList.add('hidden');
    });
    if (state) document.getElementById(state).classList.remove('hidden');
}

async function loadCandidates() {
    const qs = new URLSearchParams();
    const status   = document.getElementById('filterStatus').value;
    const search   = document.getElementById('filterSearch').value.trim();
    const position = document.getElementById('filterPosition').value.trim();
    if (status)   qs.set('status', status);
    if (search)   qs.set('search', search);
    if (position) qs.set('position', position);

    setCandidateState('stateLoading');
    try {
        const res = await fetch('/api/candidates?' + qs, { headers: apiHeaders() });
        if (!res.ok) throw new Error('HTTP ' + res.status);
        const data = await res.json();
        if (!data || data.length === 0) { setCandidateState('stateEmpty'); return; }

        document.getElementById('candidatesTbody').innerHTML = data.map(c => `
            <tr>
                <td><a href="#" onclick="openCandidate(${c.id}); return false;">${esc(c.full_name)}</a></td>
                <td>${esc(c.position)}</td>
                <td>${esc(c.email)}</td>
                <td><span class="badge badge-${c.status}">${STATUS_LABELS[c.status] || c.status}</span></td>
                <td><button class="btn btn-secondary" style="padding:5px 10px;" onclick="openCandidate(${c.id})">Открыть</button></td>
            </tr>`).join('');
        setCandidateState('candidatesTable');
    } catch(e) {
        document.getElementById('stateErrorText').textContent = 'Ошибка загрузки: ' + e.message;
        setCandidateState('stateError');
    }
}

function showAddForm() {
    document.getElementById('formTitle').textContent = 'Добавить кандидата';
    document.getElementById('editCandidateId').value = '';
    document.getElementById('candidateForm').reset();
    ['groupName','groupPos','groupEmail'].forEach(id => document.getElementById(id).classList.remove('has-error'));
    showPage('addCandidate');
}

function startEdit() {
    if (!currentCandidateId) return;
    fetch('/api/candidates/' + currentCandidateId, { headers: apiHeaders() })
        .then(r => r.json())
        .then(c => {
            document.getElementById('formTitle').textContent = 'Редактировать кандидата';
            document.getElementById('editCandidateId').value = c.id;
            document.getElementById('fieldName').value  = c.full_name;
            document.getElementById('fieldPos').value   = c.position;
            document.getElementById('fieldEmail').value = c.email;
            document.getElementById('fieldPhone').value = c.phone || '';
            ['groupName','groupPos','groupEmail'].forEach(id => document.getElementById(id).classList.remove('has-error'));
            showPage('addCandidate');
        });
}

function validateForm() {
    let ok = true;
    const name  = document.getElementById('fieldName').value.trim();
    const pos   = document.getElementById('fieldPos').value.trim();
    const email = document.getElementById('fieldEmail').value.trim();

    document.getElementById('groupName').classList.toggle('has-error', !name);
    document.getElementById('groupPos').classList.toggle('has-error', !pos);

    const emailInvalid = !email || !/\S+@\S+\.\S+/.test(email);
    document.getElementById('groupEmail').classList.toggle('has-error', emailInvalid);
    if (emailInvalid) document.getElementById('emailError').textContent = email ? 'Некорректный email' : 'Обязательное поле';

    if (!name || !pos || emailInvalid) ok = false;
    return ok;
}

async function submitCandidateForm(e) {
    e.preventDefault();
    if (!validateForm()) return;

    const editId = document.getElementById('editCandidateId').value;
    const body = {
        full_name: document.getElementById('fieldName').value.trim(),
        position:  document.getElementById('fieldPos').value.trim(),
        email:     document.getElementById('fieldEmail').value.trim(),
        phone:     document.getElementById('fieldPhone').value.trim(),
    };

    const res = editId
        ? await api('PUT',  '/candidates/' + editId, body)
        : await api('POST', '/candidates', { ...body, created_by: parseInt(currentUserId) });

    if (res.ok) {
        showPage('candidates');
    } else {
        const err = await res.json().catch(() => ({}));
        if (err.error && err.error.includes('Email')) {
            document.getElementById('groupEmail').classList.add('has-error');
            document.getElementById('emailError').textContent = err.error;
        } else {
            alert(err.error || 'Ошибка сохранения');
        }
    }
}

async function openCandidate(id) {
    currentCandidateId = id;
    try {
        const res = await fetch('/api/candidates/' + id, { headers: apiHeaders() });
        if (!res.ok) throw new Error();
        const c = await res.json();

        document.getElementById('detailName').textContent     = c.full_name;
        document.getElementById('detailPosition').textContent = c.position;
        document.getElementById('detailEmail').textContent    = c.email;
        document.getElementById('detailPhone').textContent    = c.phone || '—';
        document.getElementById('detailStatus').innerHTML     = `<span class="badge badge-${c.status}">${STATUS_LABELS[c.status]}</span>`;

        document.getElementById('btnEditCandidate').classList.toggle('hidden',   !(currentUserRole==='hr'||currentUserRole==='admin'));
        document.getElementById('btnDeleteCandidate').classList.toggle('hidden', currentUserRole !== 'admin');

        renderStatusControls(c.status);
        loadComments(id);
        showPage('candidateDetail');
    } catch {
        alert('Ошибка загрузки кандидата');
    }
}

function renderStatusControls(currentStatus) {
    const container = document.getElementById('statusControls');
    container.innerHTML = '<strong>Сменить статус:</strong>';
    if (!currentUserRole) return;
    const curIdx = STATUS_ORDER.indexOf(currentStatus);
    STATUS_ORDER.forEach((s, i) => {
        if (s === currentStatus) return;
        const isAdjacent = Math.abs(i - curIdx) === 1;
        const isReject   = s === 'rejected';
        if (!isAdjacent && !isReject) return;
        const btn = document.createElement('button');
        btn.className = 'btn btn-secondary';
        btn.textContent = STATUS_LABELS[s];
        btn.onclick = () => changeStatus(s);
        container.appendChild(btn);
    });
    if (container.children.length === 1) {
        container.innerHTML += '<span style="color:#aaa;font-size:0.85rem;">Нет доступных переходов</span>';
    }
}

async function changeStatus(newStatus) {
    const res = await api('PUT', '/candidates/' + currentCandidateId, { status: newStatus });
    if (res.ok) { openCandidate(currentCandidateId); }
    else { const e = await res.json().catch(()=>({})); alert(e.error || 'Ошибка'); }
}

async function deleteCandidate() {
    if (!confirm('Удалить кандидата? Это действие необратимо.')) return;
    const res = await api('DELETE', '/candidates/' + currentCandidateId);
    if (res.ok || res.status === 204) { showPage('candidates'); }
    else { alert('Ошибка удаления'); }
}

function setCommentsState(state) {
    ['commentsLoading','commentsEmpty','commentsError','commentsList'].forEach(id => {
        document.getElementById(id).classList.add('hidden');
    });
    document.getElementById(state).classList.remove('hidden');
}

async function loadComments(candidateId) {
    setCommentsState('commentsLoading');
    try {
        const res = await fetch('/api/candidates/' + candidateId + '/comments', { headers: apiHeaders() });
        if (!res.ok) throw new Error();
        const comments = await res.json();
        if (!comments || comments.length === 0) { setCommentsState('commentsEmpty'); return; }

        document.getElementById('commentsList').innerHTML = comments.map(c => `
            <article class="comment">
                <div class="comment-meta">
                    <span><strong>${esc(c.user_name)}</strong> · ${formatDate(c.created_at)}</span>
                    ${canDeleteComment(c) ? `<button class="btn btn-danger" style="padding:2px 10px;font-size:0.78rem;" onclick="deleteComment(${c.id})">Удалить</button>` : ''}
                </div>
                <p>${esc(c.text)}</p>
            </article>`).join('');
        setCommentsState('commentsList');
    } catch {
        setCommentsState('commentsError');
    }
}

function canDeleteComment(c) {
    return currentUserRole === 'admin' || parseInt(currentUserId) === c.user_id;
}

async function submitComment() {
    const text = document.getElementById('commentText').value.trim();
    if (!text) { alert('Введите текст комментария'); return; }
    const res = await api('POST', '/candidates/' + currentCandidateId + '/comments', { text });
    if (res.ok) {
        document.getElementById('commentText').value = '';
        loadComments(currentCandidateId);
    } else { alert('Ошибка добавления комментария'); }
}

async function deleteComment(id) {
    if (!confirm('Удалить комментарий?')) return;
    const res = await api('DELETE', '/candidate-comments/' + id);
    if (res.ok || res.status === 204) { loadComments(currentCandidateId); }
    else { alert('Ошибка удаления комментария'); }
}

function esc(s) {
    if (!s) return '';
    return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}
function formatDate(iso) {
    if (!iso) return '';
    const d = new Date(iso);
    return d.toLocaleDateString('ru-RU') + ' ' + d.toLocaleTimeString('ru-RU', { hour:'2-digit', minute:'2-digit' });
}

init();
