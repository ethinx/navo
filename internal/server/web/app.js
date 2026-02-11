const apiBase = '/api/v1';
const maxExpandLines = 500;

const statusEl = document.getElementById('status');
const sidebarSearch = document.getElementById('sidebar-search');
const sidebarRefresh = document.getElementById('sidebar-refresh');
const backBtn = document.getElementById('back-btn');
const breadcrumbTitle = document.getElementById('breadcrumb-title');
const treeEl = document.getElementById('tree');
const treeAddBtn = document.getElementById('tree-add');
const treeDelBtn = document.getElementById('tree-del');

const currentRoleEl = document.getElementById('current-role');
const roleContentEl = document.getElementById('role-content');
const roleSaveBtn = document.getElementById('role-save');
const roleReloadBtn = document.getElementById('role-reload');
const expandOutput = document.getElementById('expand-output');
const expandCount = document.getElementById('expand-count');
const editorPanel = document.querySelector('.editor');
const expandPanel = document.querySelector('.expand');

let mode = 'root'; // 'root' or 'namespace'
let namespaces = [];
let roles = [];
let selectedNamespace = '';
let selectedRole = '';
const collapsed = new Set();

function setStatus(message, isError = false) {
  statusEl.textContent = message || '';
  statusEl.style.color = isError ? '#ff6b6b' : '';
}

async function apiRequest(path, options = {}) {
  const res = await fetch(apiBase + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!res.ok) {
    let errMsg = res.statusText;
    try {
      const data = await res.json();
      if (data && data.error && data.error.message) {
        errMsg = data.error.message;
      }
    } catch (_) {
      // ignore
    }
    throw new Error(errMsg);
  }
  const text = await res.text();
  if (!text) return null;
  return JSON.parse(text);
}

function updateBreadcrumb() {
  if (mode === 'root') {
    breadcrumbTitle.textContent = 'Root';
    backBtn.classList.add('hidden');
    sidebarSearch.placeholder = 'Search namespaces';
    treeAddBtn.textContent = 'Add Namespace';
    treeDelBtn.textContent = 'Delete Namespace';
  } else {
    breadcrumbTitle.textContent = selectedNamespace;
    backBtn.classList.remove('hidden');
    sidebarSearch.placeholder = 'Search roles';
    treeAddBtn.textContent = 'Add Role';
    treeDelBtn.textContent = selectedRole ? 'Delete Role' : 'Delete Namespace';
  }
  updateDeleteButton();
  updateContentVisibility();
}

function updateDeleteButton() {
  if (mode === 'root') {
    treeDelBtn.disabled = true;
  } else {
    treeDelBtn.disabled = !selectedNamespace;
  }
}

function updateContentVisibility() {
  if (mode === 'root') {
    editorPanel.classList.add('hidden');
    expandPanel.classList.add('hidden');
  } else {
    editorPanel.classList.remove('hidden');
    expandPanel.classList.remove('hidden');
  }
}

function renderTree(items, isRoleTree = false) {
  treeEl.innerHTML = '';
  if (!items || items.length === 0) {
    treeEl.textContent = 'No data';
    return;
  }
  if (!isRoleTree) {
    const ul = document.createElement('ul');
    items.forEach((ns) => {
      const li = document.createElement('li');
      const row = document.createElement('div');
      row.className = 'tree-row';

      const label = document.createElement('span');
      label.textContent = ns;
      label.title = ns;
      label.className = 'node leaf';
      label.addEventListener('click', () => enterNamespace(ns));

      const delBtn = document.createElement('button');
      delBtn.className = 'tree-action-btn secondary';
      delBtn.textContent = 'Delete';
      delBtn.addEventListener('click', (event) => {
        event.stopPropagation();
        deleteNamespaceByName(ns);
      });

      row.appendChild(label);
      row.appendChild(delBtn);
      li.appendChild(row);
      ul.appendChild(li);
    });
    treeEl.appendChild(ul);
    return;
  }

  const tree = buildRoleTree(items, selectedNamespace);
  treeEl.appendChild(renderRoleNode(tree));
}

function buildRoleTree(rolesList, ns) {
  const root = { fullName: '', children: [] };
  const nodes = new Map();
  const roleSet = new Set(rolesList);

  function getNode(suffix) {
    if (!nodes.has(suffix)) {
      nodes.set(suffix, { suffix, fullName: ns + '.' + suffix, children: [] });
    }
    return nodes.get(suffix);
  }

  function findParentSuffix(suffix) {
    const parts = suffix.split('.');
    for (let i = parts.length - 1; i > 0; i--) {
      const candidate = parts.slice(0, i).join('.');
      if (roleSet.has(ns + '.' + candidate)) {
        return candidate;
      }
    }
    return '';
  }

  rolesList.forEach((role) => {
    const suffix = role.startsWith(ns + '.') ? role.slice(ns.length + 1) : role;
    getNode(suffix);
  });

  rolesList.forEach((role) => {
    const suffix = role.startsWith(ns + '.') ? role.slice(ns.length + 1) : role;
    const node = getNode(suffix);
    const parentSuffix = findParentSuffix(suffix);
    if (parentSuffix) {
      const parent = getNode(parentSuffix);
      parent.children.push(node);
    } else {
      root.children.push(node);
    }
  });

  function sortTree(node) {
    node.children.sort((a, b) => a.fullName.localeCompare(b.fullName));
    node.children.forEach((child) => sortTree(child));
  }

  sortTree(root);
  return root;
}

function renderRoleNode(node) {
  const ul = document.createElement('ul');
  node.children.forEach((child) => {
    const li = document.createElement('li');
    const row = document.createElement('div');
    row.className = 'tree-row';

    const toggle = document.createElement('span');
    const fullRole = child.fullName;
    const hasChildren = child.children.length > 0;
    const isCollapsed = collapsed.has(fullRole);
    toggle.className = 'toggle' + (hasChildren ? '' : ' muted');
    toggle.textContent = hasChildren ? (isCollapsed ? '+' : '-') : '';
    toggle.addEventListener('click', (event) => {
      event.stopPropagation();
      if (!hasChildren) return;
      if (isCollapsed) {
        collapsed.delete(fullRole);
      } else {
        collapsed.add(fullRole);
      }
      renderTree(filterList(roles, sidebarSearch.value), true);
    });

    const span = document.createElement('span');
    span.textContent = fullRole;
    span.title = fullRole;
    span.className = 'node node-label' + (fullRole === selectedRole ? ' active' : '');
    span.addEventListener('click', () => {
      selectRole(fullRole);
      if (hasChildren) {
        if (collapsed.has(fullRole)) {
          collapsed.delete(fullRole);
        } else {
          collapsed.add(fullRole);
        }
        renderTree(filterList(roles, sidebarSearch.value), true);
      }
    });
    row.appendChild(toggle);
    row.appendChild(span);
    li.appendChild(row);
    if (hasChildren && !isCollapsed) {
      li.appendChild(renderRoleNode(child));
    }
    ul.appendChild(li);
  });
  return ul;
}

function filterList(list, keyword) {
  if (!keyword) return list;
  const q = keyword.toLowerCase();
  return list.filter((item) => item.toLowerCase().includes(q));
}

async function loadNamespaces() {
  setStatus('Loading namespaces...');
  try {
    const data = await apiRequest('/namespaces');
    namespaces = data?.namespaces || [];
    renderTree(filterList(namespaces, sidebarSearch.value));
    setStatus('Namespaces loaded');
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function loadRoles(ns) {
  if (!ns) return;
  setStatus('Loading roles...');
  try {
    const data = await apiRequest(`/roles?namespace=${encodeURIComponent(ns)}`);
    roles = data?.roles || [];
    const tree = buildRoleTree(roles, ns);
    collapsed.clear();
    applyDefaultCollapse(tree);
    const filtered = filterList(roles, sidebarSearch.value);
    renderTree(filtered, true);
    setStatus('Roles loaded');
  } catch (err) {
    setStatus(err.message, true);
  }
}

function enterNamespace(ns) {
  selectedNamespace = ns;
  mode = 'namespace';
  sidebarSearch.value = '';
  collapsed.clear();
  updateBreadcrumb();
  loadRoles(ns);
}

function exitNamespace() {
  mode = 'root';
  selectedNamespace = '';
  roles = [];
  sidebarSearch.value = '';
  collapsed.clear();
  updateBreadcrumb();
  renderTree(filterList(namespaces, sidebarSearch.value));
  clearRoleSelection();
}

function selectNamespace(ns) {
  if (mode !== 'root') {
    enterNamespace(ns);
    return;
  }
  selectedNamespace = ns;
  updateBreadcrumb();
  renderTree(filterList(namespaces, sidebarSearch.value));
}

function applyDefaultCollapse(node, depth = 0) {
  node.children.forEach((child) => {
    const childDepth = depth + 1;
    if (child.children.length > 0 && childDepth >= 1) {
      collapsed.add(child.fullName);
    }
    applyDefaultCollapse(child, childDepth);
  });
}

function clearRoleSelection() {
  selectedRole = '';
  currentRoleEl.textContent = '(none)';
  roleContentEl.value = '';
  roleContentEl.disabled = true;
  roleSaveBtn.disabled = true;
  roleReloadBtn.disabled = true;
  expandOutput.textContent = '';
  expandCount.textContent = '';
  updateBreadcrumb();
  updateDeleteButton();
}

async function selectRole(role) {
  selectedRole = role;
  currentRoleEl.textContent = role;
  roleContentEl.disabled = false;
  roleSaveBtn.disabled = false;
  roleReloadBtn.disabled = false;
  updateBreadcrumb();
  updateDeleteButton();
  await loadRoleContent();
  await expandRole();
}

async function loadRoleContent() {
  if (!selectedRole) return;
  setStatus('Loading role content...');
  try {
    const data = await apiRequest(`/roles/${encodeURIComponent(selectedRole)}`);
    roleContentEl.value = data?.content || '';
    setStatus('Role content loaded');
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function saveRoleContent() {
  if (!selectedRole) return;
  setStatus('Saving role content...');
  try {
    await apiRequest(`/roles/${encodeURIComponent(selectedRole)}`, {
      method: 'PUT',
      body: JSON.stringify({ content: roleContentEl.value }),
    });
    setStatus('Role saved');
    await expandRole();
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function expandRole() {
  if (!selectedRole) return;
  setStatus('Expanding role...');
  try {
    const data = await apiRequest(`/roles/@${encodeURIComponent(selectedRole)}`);
    const items = data?.items || [];
    const shown = items.slice(0, maxExpandLines);
    expandOutput.textContent = shown.join('\n');
    if (items.length > maxExpandLines) {
      expandCount.textContent = `Showing ${maxExpandLines} of ${items.length}`;
    } else {
      expandCount.textContent = `Total ${items.length}`;
    }
    setStatus('Expand done');
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function addNamespace() {
  const name = prompt('Enter namespace name');
  if (!name) return;
  setStatus('Creating namespace...');
  try {
    await apiRequest('/namespaces', {
      method: 'POST',
      body: JSON.stringify({ name: name.trim() }),
    });
    setStatus('Namespace created');
    await loadNamespaces();
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function addRole() {
  const suffix = prompt('Enter role name (without namespace)');
  if (!suffix) return;
  const role = selectedNamespace + '.' + suffix.trim();
  setStatus('Creating role...');
  try {
    await apiRequest(`/roles/${encodeURIComponent(role)}`, {
      method: 'PUT',
      body: JSON.stringify({ content: '' }),
    });
    setStatus('Role created');
    await loadRoles(selectedNamespace);
    await selectRole(role);
  } catch (err) {
    setStatus(err.message, true);
  }
}

async function deleteNamespace() {
  if (!selectedNamespace) return;
  const target = selectedNamespace;
  const ok = confirm(`Delete namespace ${target}? This will remove all roles inside.`);
  if (!ok) return;
  setStatus('Deleting namespace...');
  try {
    await apiRequest(`/namespaces/${encodeURIComponent(target)}`, {
      method: 'DELETE',
    });
    setStatus('Namespace deleted');
    if (mode === 'namespace' && selectedNamespace === target) {
      exitNamespace();
    } else {
      if (selectedNamespace === target) {
        selectedNamespace = '';
      }
      updateBreadcrumb();
      renderTree(filterList(namespaces, sidebarSearch.value));
    }
    await loadNamespaces();
  } catch (err) {
    setStatus(err.message, true);
  }
}

function deleteNamespaceByName(name) {
  if (!name) return;
  const previous = selectedNamespace;
  selectedNamespace = name;
  deleteNamespace().finally(() => {
    selectedNamespace = previous;
  });
}

async function deleteRole() {
  if (!selectedRole) return;
  const ok = confirm(`Delete role ${selectedRole}?`);
  if (!ok) return;
  setStatus('Deleting role...');
  try {
    await apiRequest(`/roles/${encodeURIComponent(selectedRole)}`, {
      method: 'DELETE',
    });
    setStatus('Role deleted');
    selectedRole = '';
    clearRoleSelection();
    await loadRoles(selectedNamespace);
  } catch (err) {
    setStatus(err.message, true);
  }
}

function bindEvents() {
  sidebarRefresh.addEventListener('click', () => {
    if (mode === 'root') {
      loadNamespaces();
    } else {
      loadRoles(selectedNamespace);
    }
  });
  sidebarSearch.addEventListener('input', () => {
    if (mode === 'root') {
      renderTree(filterList(namespaces, sidebarSearch.value));
    } else {
      const filtered = filterList(roles, sidebarSearch.value);
      renderTree(filtered, true);
    }
  });
  backBtn.addEventListener('click', exitNamespace);
  roleSaveBtn.addEventListener('click', saveRoleContent);
  roleReloadBtn.addEventListener('click', loadRoleContent);
  treeAddBtn.addEventListener('click', () => {
    if (mode === 'root') {
      addNamespace();
    } else {
      addRole();
    }
  });
  treeDelBtn.addEventListener('click', () => {
    if (mode === 'root') {
      deleteNamespace();
    } else {
      if (selectedRole) {
        deleteRole();
      } else {
        deleteNamespace();
      }
    }
  });
}

updateBreadcrumb();
bindEvents();
loadNamespaces();
