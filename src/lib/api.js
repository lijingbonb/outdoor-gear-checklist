// 后端 API 客户端 + 前后端数据结构互转。
// 前端:projects[{ id, name, categories:[嵌套树], equipment:[...] }]
// 后端:{ projects:[], categories:[扁平,含 projectId/parentId], equipment:[扁平,含 projectId] }

const BASE = '/api'; // 开发走 webpack 代理,生产走 nginx 反代,都是同源 /api

export function getToken() {
  return typeof localStorage !== 'undefined' ? localStorage.getItem('token') : null;
}
export function setToken(t) {
  if (typeof localStorage === 'undefined') return;
  if (t) localStorage.setItem('token', t);
  else localStorage.removeItem('token');
}

async function req(path, { method = 'GET', body, auth = false } = {}) {
  const headers = { 'Content-Type': 'application/json' };
  if (auth) {
    const t = getToken();
    if (t) headers.Authorization = `Bearer ${t}`;
  }
  const res = await fetch(BASE + path, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.error || `请求失败 (${res.status})`);
    err.status = res.status;
    throw err;
  }
  return data;
}

export const api = {
  register: (email, password) => req('/auth/register', { method: 'POST', body: { email, password } }),
  login: (email, password) => req('/auth/login', { method: 'POST', body: { email, password } }),
  pull: () => req('/sync', { auth: true }),
  push: (payload) => req('/sync', { method: 'POST', auth: true, body: payload }),
  del: (payload) => req('/sync/delete', { method: 'POST', auth: true, body: payload }),
};

// ---- 结构互转 ----

const nowIso = () => new Date().toISOString();

function flattenCategories(cats, projectId, out) {
  for (const c of cats || []) {
    out.push({
      id: c.id,
      projectId,
      parentId: c.parentId != null ? c.parentId : null,
      name: c.name,
      updatedAt: c.updatedAt || nowIso(),
    });
    if (c.children && c.children.length) flattenCategories(c.children, projectId, out);
  }
}

// 前端整份 → 后端整份
export function toBackend(projects, library = []) {
  const P = [];
  const C = [];
  const E = [];
  for (const p of projects || []) {
    P.push({
      id: p.id,
      name: p.name,
      createdAt: p.createdAt || nowIso(),
      updatedAt: p.updatedAt || p.createdAt || nowIso(),
    });
    flattenCategories(p.categories, p.id, C);
    for (const e of p.equipment || []) {
      E.push({
        id: e.id,
        projectId: p.id,
        categoryId: e.categoryId != null ? e.categoryId : null,
        name: e.name,
        weight: e.weight,
        price: e.price,
        notes: e.notes,
        updatedAt: e.updatedAt || e.addedAt || nowIso(),
      });
    }
  }
  const L = (library || []).map((l) => ({
    id: l.id,
    name: l.name,
    weight: l.weight,
    price: l.price,
    notes: l.notes,
    updatedAt: l.updatedAt || nowIso(),
  }));
  return { projects: P, categories: C, equipment: E, library: L };
}

// 后端整份 → 前端整份(重建分类树)
export function toFrontend({ projects = [], categories = [], equipment = [] }) {
  const byProject = {};
  for (const p of projects) {
    byProject[p.id] = { ...p, categories: [], equipment: [] };
  }
  const catById = {};
  for (const c of categories) {
    catById[c.id] = { id: c.id, name: c.name, parentId: c.parentId != null ? c.parentId : null, updatedAt: c.updatedAt, children: [] };
  }
  for (const c of categories) {
    const node = catById[c.id];
    if (c.parentId && catById[c.parentId]) {
      catById[c.parentId].children.push(node);
    } else if (byProject[c.projectId]) {
      byProject[c.projectId].categories.push(node);
    }
  }
  for (const e of equipment) {
    if (byProject[e.projectId]) {
      byProject[e.projectId].equipment.push({
        id: e.id,
        categoryId: e.categoryId != null ? e.categoryId : null,
        name: e.name,
        weight: e.weight,
        price: e.price,
        notes: e.notes,
        updatedAt: e.updatedAt,
      });
    }
  }
  return Object.values(byProject);
}
