import React, { useState, useEffect, useRef } from 'react';
import { Plus, Trash2, Menu, Package, Download, Upload } from 'lucide-react';
import { Toaster, toast } from 'sonner';
import { useLocalStorage } from './hooks/useLocalStorage';
import { useVisualViewport } from './hooks/useVisualViewport';
import ProjectSelector from './components/ProjectSelector';
import CategoryTree from './components/CategoryTree';
import CategorizedEquipmentList from './components/CategorizedEquipmentList';
import WeightChart from './components/WeightChart';
import ProjectForm from './components/ProjectForm';
import { Button } from './components/Button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from './components/Dialog';
import { uuid } from './lib/uuid';
import { api, toBackend, toFrontend } from './lib/api';
import { useAuth } from './context/AuthContext';
import AuthDialog from './components/AuthDialog';
import LibraryPicker from './components/LibraryPicker';

// 把一个项目整体复制成"(本地导入)"副本:所有实体重新生成 UUID 并修正引用
function copyProjectAsImport(project) {
  const idMap = {};
  const remapId = (oldId) => {
    if (!(oldId in idMap)) idMap[oldId] = uuid();
    return idMap[oldId];
  };
  const cloneCats = (cats) =>
    (cats || []).map((c) => ({
      ...c,
      id: remapId(c.id),
      parentId: c.parentId != null ? remapId(c.parentId) : null,
      children: cloneCats(c.children),
      updatedAt: new Date().toISOString(),
    }));
  const categories = cloneCats(project.categories);
  const equipment = (project.equipment || []).map((e) => ({
    ...e,
    id: uuid(),
    categoryId: e.categoryId != null ? remapId(e.categoryId) : null,
    updatedAt: new Date().toISOString(),
  }));
  return {
    ...project,
    id: uuid(),
    name: `${project.name} (本地导入)`,
    categories,
    equipment,
    createdAt: project.createdAt || new Date().toISOString(),
    updatedAt: new Date().toISOString(),
  };
}

// 收集某分类及其所有后代分类的 id(删除级联用)
function collectCategorySubtreeIds(categories, targetId) {
  const ids = [];
  const walk = (cats, hit) => {
    for (const c of cats || []) {
      const isHit = hit || c.id === targetId;
      if (isHit) ids.push(c.id);
      if (c.children && c.children.length) walk(c.children, isHit);
    }
  };
  walk(categories, false);
  return ids;
}

// 收集一个项目下所有分类 id(删除项目级联用)
function allCategoryIds(categories) {
  const ids = [];
  const walk = (cats) => {
    for (const c of cats || []) {
      ids.push(c.id);
      if (c.children && c.children.length) walk(c.children);
    }
  };
  walk(categories);
  return ids;
}

// 在嵌套分类树里按 id 找分类名
function findCategoryName(categories, id) {
  for (const c of categories || []) {
    if (c.id === id) return c.name;
    const found = findCategoryName(c.children, id);
    if (found) return found;
  }
  return null;
}

export default function App() {
  useVisualViewport();
  const [projects, setProjects] = useLocalStorage('projects', []);
  const [library, setLibrary] = useLocalStorage('library', []); // 常用装备收藏库(跨设备同步)
  const [pickerCategoryId, setPickerCategoryId] = useState(null); // 打开复用弹窗的目标分类
  const [selectedProjectId, setSelectedProjectId] = useLocalStorage('selectedProjectId', null);
  const [expandedCategories, setExpandedCategories] = useLocalStorage('expandedCategories', {});
  const [editingProjectName, setEditingProjectName] = useState(false);
  const [projectNameDraft, setProjectNameDraft] = useState('');
  const [showProjectForm, setShowProjectForm] = useState(false);
  const [showMobileMenu, setShowMobileMenu] = useState(false);

  const { isLoggedIn, user, logout } = useAuth();
  const [showAuth, setShowAuth] = useState(false);
  const syncTimer = useRef(null);
  const syncReady = useRef(false); // 初次拉取完成前不回推,避免把云端覆盖成空
  const initedRef = useRef(false);
  const importInputRef = useRef(null);

  const renderAuthControl = () =>
    isLoggedIn ? (
      <div className="flex items-center gap-2 text-xs text-neutral-500 min-w-0">
        <span className="truncate max-w-[120px]">{user?.email}</span>
        <button onClick={logout} className="text-neutral-400 hover:text-red-600 flex-shrink-0">
          退出
        </button>
      </div>
    ) : (
      <Button variant="outline" size="sm" className="h-8 text-xs" onClick={() => { setShowMobileMenu(false); setShowAuth(true); }}>
        登录 / 注册
      </Button>
    );

  // 项目名：点击标题就地改名（Enter/失焦提交,Esc 取消）,改动经防抖 push 同步云端
  const renderProjectTitle = (baseClass, location) =>
    editingProjectName === location ? (
      <input
        aria-label="项目名称"
        className={`${baseClass} w-full min-w-0 bg-white border border-neutral-400 rounded px-2 py-0.5 focus:outline-none focus:ring-2 focus:ring-neutral-900/15`}
        value={projectNameDraft}
        onChange={(e) => setProjectNameDraft(e.target.value)}
        onBlur={() => {
          handleUpdateProjectName(selectedProject.id, projectNameDraft);
          setEditingProjectName(false);
        }}
        onKeyDown={(e) => {
          if (e.nativeEvent.isComposing) return;
          if (e.key === 'Enter') {
            handleUpdateProjectName(selectedProject.id, projectNameDraft);
            setEditingProjectName(false);
          }
          if (e.key === 'Escape') setEditingProjectName(false);
        }}
        autoFocus
      />
    ) : (
      <h1 className={`${baseClass} min-w-0`}>
      <button type="button" className="touch-target block max-w-full truncate text-left hover:text-neutral-600"
        onClick={() => {
          setProjectNameDraft(selectedProject.name);
          setEditingProjectName(location);
        }}
        title="点击重命名项目"
      >
        {selectedProject.name}
      </button>
      </h1>
    );

  // 登录成功:把本地(游客)数据并入账号,再以云端为准(只增不删)
  const handleAuthed = async () => {
    try {
      syncReady.current = false;
      const server = toFrontend(await api.pull());
      const local = projects;
      let toPush = [];
      if (local.length && server.length) {
        toPush = local.map(copyProjectAsImport); // 首次碰撞:本地整份作为"(本地导入)"副本
      } else if (local.length) {
        toPush = local; // 账号为空 → 本地当种子上传
      }
      // 项目(视碰撞情况)+ 本地收藏库一并上传(LWW 合并)
      if (toPush.length || library.length) {
        await api.push(toBackend(toPush, library));
      }
      const mergedData = await api.pull();
      const mergedProjects = toFrontend(mergedData);
      setProjects(mergedProjects);
      setLibrary(mergedData.library || []);
      if (mergedProjects.length) setSelectedProjectId(mergedProjects[0].id);
      syncReady.current = true;
      toast.success('已同步到云端');
    } catch (e) {
      syncReady.current = true;
      toast.error(e.message || '同步失败');
    }
  };

  // 挂载时若已登录(带 token 刷新页面)→ 直接拉取云端(不重复合并本地缓存)
  useEffect(() => {
    if (initedRef.current) return;
    initedRef.current = true;
    if (!isLoggedIn) return;
    syncReady.current = false;
    api
      .pull()
      .then((data) => {
        const merged = toFrontend(data);
        setProjects(merged);
        setLibrary(data.library || []);
        if (merged.length && !merged.find((p) => p.id === selectedProjectId)) {
          setSelectedProjectId(merged[0].id);
        }
      })
      .catch(() => {})
      .finally(() => {
        syncReady.current = true;
      });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // 登录状态:本地数据变化 → 防抖回推到云端
  useEffect(() => {
    if (!isLoggedIn || !syncReady.current) return undefined;
    if (syncTimer.current) clearTimeout(syncTimer.current);
    syncTimer.current = setTimeout(() => {
      api.push(toBackend(projects, library)).catch(() => {});
    }, 800);
    return () => {
      if (syncTimer.current) clearTimeout(syncTimer.current);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projects, library, isLoggedIn]);

  const selectedProject = projects.find((p) => p.id === selectedProjectId);
  const equipCount = selectedProject ? selectedProject.equipment.length : 0;
  const totalWeight = selectedProject
    ? selectedProject.equipment.reduce((sum, e) => sum + (e.weight || 0), 0)
    : 0;

  const handleAddProject = (projectName) => {
    const newProject = {
      id: uuid(),
      name: projectName,
      categories: [],
      equipment: [],
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };
    setProjects([...projects, newProject]);
    setSelectedProjectId(newProject.id);
    setShowProjectForm(false);
    toast.success(`项目 "${projectName}" 创建成功`);
  };

  const handleDeleteProject = (projectId) => {
    if (window.confirm('确定要删除这个项目吗？')) {
      const project = projects.find(p => p.id === projectId);
      const projectName = project?.name;
      const remaining = projects.filter((p) => p.id !== projectId);
      setProjects(remaining);
      if (selectedProjectId === projectId) {
        setSelectedProjectId(remaining.length > 0 ? remaining[0].id : null);
      }
      if (isLoggedIn && project) {
        api.del({
          projects: [projectId],
          categories: allCategoryIds(project.categories),
          equipment: (project.equipment || []).map((e) => e.id),
        }).catch(() => {});
      }
      toast.success(`项目 "${projectName}" 已删除`);
    }
  };

  const handleAddCategory = (categoryName, parentId = null) => {
    if (!selectedProject) return;

    const newCategory = {
      id: uuid(),
      name: categoryName,
      parentId,
      children: [],
      updatedAt: new Date().toISOString(),
    };

    const updatedProject = { ...selectedProject };
    if (parentId) {
      const findAndAddChild = (categories) => {
        for (let cat of categories) {
          if (cat.id === parentId) {
            cat.children = cat.children || [];
            cat.children.push(newCategory);
            return true;
          }
          if (cat.children && findAndAddChild(cat.children)) {
            return true;
          }
        }
        return false;
      };
      findAndAddChild(updatedProject.categories);
    } else {
      updatedProject.categories.push(newCategory);
    }

    const updatedProjects = projects.map((p) => (p.id === selectedProject.id ? updatedProject : p));
    setProjects(updatedProjects);
  };

  const handleAddEquipmentInline = (categoryId) => {
    if (!selectedProject) return;

    const newEquipment = {
      id: uuid(),
      name: '新装备',
      categoryId,
      weight: null,
      price: null,
      notes: null,
      addedAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };

    const updatedProject = {
      ...selectedProject,
      equipment: [...selectedProject.equipment, newEquipment],
    };

    const updatedProjects = projects.map((p) => (p.id === selectedProject.id ? updatedProject : p));
    setProjects(updatedProjects);
  };

  // ---- 常用装备收藏库 ----
  const handleAddToLibrary = (equip) => {
    const name = (equip.name || '').trim();
    if (!name || name === '新装备') {
      toast.error('请先给装备取个名字再收藏');
      return;
    }
    if (library.some((l) => (l.name || '').trim().toLowerCase() === name.toLowerCase())) {
      toast.info(`「${name}」已在常用装备`);
      return;
    }
    setLibrary([
      ...library,
      {
        id: uuid(),
        name,
        weight: equip.weight ?? null,
        price: equip.price ?? null,
        notes: equip.notes ?? null,
        updatedAt: new Date().toISOString(),
      },
    ]);
    toast.success(`已加入常用装备：「${name}」`);
  };

  const handleRemoveFromLibrary = (id) => {
    setLibrary(library.filter((l) => l.id !== id));
    if (isLoggedIn) api.del({ library: [id] }).catch(() => {});
  };

  const handleReuseFromLibrary = (categoryId, libItem) => {
    if (!selectedProject) return;
    const newEquipment = {
      id: uuid(),
      name: libItem.name,
      categoryId,
      weight: libItem.weight ?? null,
      price: libItem.price ?? null,
      notes: libItem.notes ?? null,
      addedAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };
    const updatedProject = {
      ...selectedProject,
      equipment: [...selectedProject.equipment, newEquipment],
    };
    const updatedProjects = projects.map((p) => (p.id === selectedProject.id ? updatedProject : p));
    setProjects(updatedProjects);
    toast.success(`已添加：「${libItem.name}」`);
  };

  const handleDeleteEquipment = (equipmentId) => {
    if (!selectedProject) return;

    const equipmentName = selectedProject.equipment.find(e => e.id === equipmentId)?.name;
    const updatedProject = {
      ...selectedProject,
      equipment: selectedProject.equipment.filter((e) => e.id !== equipmentId),
    };

    const updatedProjects = projects.map((p) => (p.id === selectedProject.id ? updatedProject : p));
    setProjects(updatedProjects);
    if (isLoggedIn) api.del({ equipment: [equipmentId] }).catch(() => {});
    toast.success(`装备 "${equipmentName}" 已删除`);
  };

  const handleUpdateEquipment = (updatedItem) => {
    if (!selectedProject) return;

    const updatedProject = {
      ...selectedProject,
      equipment: selectedProject.equipment.map((e) =>
        e.id === updatedItem.id ? { ...updatedItem, updatedAt: new Date().toISOString() } : e
      ),
    };

    const updatedProjects = projects.map((p) => (p.id === selectedProject.id ? updatedProject : p));
    setProjects(updatedProjects);
  };

  const handleToggleCategory = (categoryId) => {
    setExpandedCategories({
      ...expandedCategories,
      [categoryId]: !expandedCategories[categoryId],
    });
  };

  const handleDeleteCategory = (categoryId) => {
    if (!selectedProject) return;

    // 级联:该分类 + 所有后代分类,以及它们名下的全部装备
    const catIds = collectCategorySubtreeIds(selectedProject.categories, categoryId);
    const equipIds = selectedProject.equipment
      .filter((e) => catIds.includes(e.categoryId))
      .map((e) => e.id);

    const deleteRecursive = (categories) => {
      return categories.filter((cat) => {
        if (cat.id === categoryId) return false;
        if (cat.children) {
          cat.children = deleteRecursive(cat.children);
        }
        return true;
      });
    };

    const updatedProject = {
      ...selectedProject,
      categories: deleteRecursive(selectedProject.categories),
      equipment: selectedProject.equipment.filter((e) => !catIds.includes(e.categoryId)),
    };

    const updatedProjects = projects.map((p) => (p.id === selectedProject.id ? updatedProject : p));
    setProjects(updatedProjects);
    if (isLoggedIn) api.del({ categories: catIds, equipment: equipIds }).catch(() => {});
  };

  const handleUpdateCategoryName = (categoryId, newName) => {
    if (!selectedProject || !newName.trim()) return;

    const updateRecursive = (categories) => {
      return categories.map((cat) => {
        if (cat.id === categoryId) {
          return { ...cat, name: newName.trim(), updatedAt: new Date().toISOString() };
        }
        if (cat.children) {
          cat.children = updateRecursive(cat.children);
        }
        return cat;
      });
    };

    const updatedProject = {
      ...selectedProject,
      categories: updateRecursive(selectedProject.categories),
    };

    const updatedProjects = projects.map((p) => (p.id === selectedProject.id ? updatedProject : p));
    setProjects(updatedProjects);
  };

  const handleUpdateProjectName = (projectId, newName) => {
    const name = (newName || '').trim();
    if (!name) return;
    const updatedProjects = projects.map((p) =>
      p.id === projectId ? { ...p, name, updatedAt: new Date().toISOString() } : p
    );
    setProjects(updatedProjects);
  };

  const handleExportData = (format = 'json') => {
    if (!selectedProject) {
      toast.error('请先选择一个项目');
      return;
    }

    const exportData = {
      projectName: selectedProject.name,
      exportDate: new Date().toISOString(),
      categories: selectedProject.categories,
      equipment: selectedProject.equipment,
    };

    let content, filename, type;

    if (format === 'json') {
      content = JSON.stringify(exportData, null, 2);
      filename = `${selectedProject.name}-${Date.now()}.json`;
      type = 'application/json';
    } else if (format === 'csv') {
      const headers = ['装备名称', '分类', '重量(kg)', '价格(¥)', '备注'];
      const getCategoryName = (categoryId) => {
        const findCategory = (cats) => {
          for (let cat of cats) {
            if (cat.id === categoryId) return cat.name;
            if (cat.children) {
              const found = findCategory(cat.children);
              if (found) return found;
            }
          }
          return null;
        };
        return findCategory(selectedProject.categories) || '未分类';
      };

      const rows = selectedProject.equipment.map((item) => [
        item.name,
        getCategoryName(item.categoryId),
        item.weight || '',
        item.price || '',
        item.notes || '',
      ]);

      content = [headers, ...rows]
        .map((row) =>
          row.map((cell) => `"${String(cell).replace(/"/g, '""')}"`)
            .join(',')
        )
        .join('\n');
      filename = `${selectedProject.name}-${Date.now()}.csv`;
      type = 'text/csv;charset=utf-8;';
    }

    const link = document.createElement('a');
    const blob = new Blob([content], { type });
    link.setAttribute('href', URL.createObjectURL(blob));
    link.setAttribute('download', filename);
    link.style.visibility = 'hidden';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    toast.success(`已导出为 ${format.toUpperCase()}`);
  };

  const handleImportData = (e) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (event) => {
      try {
        const importedData = JSON.parse(event.target.result);

        if (typeof importedData.projectName !== 'string' || !importedData.projectName.trim() ||
            !Array.isArray(importedData.categories) || !Array.isArray(importedData.equipment)) {
          throw new Error('无效的导入文件格式');
        }

        const newProject = {
          ...copyProjectAsImport({
            name: importedData.projectName,
            categories: importedData.categories,
            equipment: importedData.equipment,
          }),
          name: `${importedData.projectName} (导入)`,
        };

        setProjects([...projects, newProject]);
        setSelectedProjectId(newProject.id);
        setShowMobileMenu(false);
        toast.success(`项目 "${newProject.name}" 导入成功`);
      } catch (error) {
        toast.error(`导入失败：${error.message}`);
      }
    };
    reader.onerror = () => toast.error('导入失败：无法读取文件');
    reader.readAsText(file);
    e.target.value = '';
  };

  const handleQuickAddCategory = () => {
    handleAddCategory('新分类');
    toast.success('已添加分类，点击名称可重命名');
  };

  const renderDataControls = () => (
    <div className="space-y-2">
      <div className="flex gap-2">
        {['json', 'csv'].map((format) => (
          <Button key={format} onClick={() => handleExportData(format)} variant="outline"
            size="sm" className="flex-1 text-xs" aria-label={`导出 ${format.toUpperCase()}`}>
            <Download size={14} className="mr-1" />{format.toUpperCase()}
          </Button>
        ))}
      </div>
      <Button variant="outline" className="w-full text-xs" onClick={() => importInputRef.current?.click()}>
        <Upload size={14} className="mr-1" />导入 JSON
      </Button>
    </div>
  );

  return (
    <div className="app-shell bg-neutral-50 text-neutral-900">
      <input ref={importInputRef} type="file" accept=".json,application/json"
        aria-label="导入项目文件" onChange={handleImportData} className="hidden" />
      {!selectedProject ? (
        /* 没有项目时的全屏欢迎界面 */
        <div className="app-shell app-layout flex items-center justify-center">
          <div className="min-w-0 bg-white rounded-2xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] px-5 sm:px-8 py-12 text-center max-w-sm">
            <div className="w-14 h-14 rounded-2xl bg-neutral-900 flex items-center justify-center mx-auto mb-5">
              <Package size={26} className="text-white" />
            </div>
            <h2 className="text-xl font-semibold tracking-tight text-neutral-900 mb-2">
              欢迎使用装备清单
            </h2>
            <p className="text-sm text-neutral-500 mb-6 leading-relaxed">
              为每一次出行（如「五台山」）建立一个项目，<br />记录和调整你的轻量化徒步装备
            </p>
            {projects.length > 0 && (
              <div className="mb-3 text-left">
                <ProjectSelector
                  projects={projects}
                  selectedProjectId={selectedProjectId}
                  onSelectProject={setSelectedProjectId}
                />
              </div>
            )}
            <Button onClick={() => setShowProjectForm(true)} className="w-full">
              <Plus size={18} className="mr-2" />
              {projects.length === 0 ? '创建第一个项目' : '新建项目'}
            </Button>
            <Button variant="outline" className="w-full mt-3" onClick={() => importInputRef.current?.click()}>
              <Upload size={16} className="mr-2" />导入 JSON
            </Button>
            <div className="mt-4 flex justify-center">{renderAuthControl()}</div>
          </div>
        </div>
      ) : (
        /* 有项目时的布局：顶部标题栏 + 三栏 */
        <div className="app-layout app-shell lg:h-[100dvh] lg:flex lg:flex-col lg:overflow-hidden">
          {/* 顶部标题栏（桌面）——锚定整个页面，突出当前项目 */}
          <header className="hidden lg:flex items-center justify-between gap-4 bg-white rounded-xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] px-5 py-3.5 mb-3 shrink-0">
            <div className="flex items-center gap-3 min-w-0">
              <div className="w-10 h-10 rounded-lg bg-neutral-900 flex items-center justify-center flex-shrink-0">
                <Package size={20} className="text-white" />
              </div>
              <div className="min-w-0">
                {renderProjectTitle('text-lg font-semibold tracking-tight text-neutral-900 leading-tight', 'desktop')}
                <p className="text-xs text-neutral-500 mt-0.5">
                  共 {equipCount} 件装备 · 总重 {totalWeight.toFixed(2)} kg
                </p>
              </div>
            </div>
            <div className="flex items-center gap-2 flex-shrink-0">
              {renderAuthControl()}
              <div className="w-44">
                <ProjectSelector
                  projects={projects}
                  selectedProjectId={selectedProjectId}
                  onSelectProject={setSelectedProjectId}
                />
              </div>
              <Button onClick={() => setShowProjectForm(true)} className="h-10">
                <Plus size={16} className="mr-1.5" />
                <span className="text-sm font-medium">新建项目</span>
              </Button>
              <Button
                onClick={() => handleDeleteProject(selectedProject.id)}
                variant="destructive"
                size="icon"
                className="h-10 w-10"
                title="删除当前项目"
              >
                <Trash2 size={16} />
              </Button>
            </div>
          </header>

          <div className="grid grid-cols-12 gap-5 items-stretch lg:flex-1 lg:min-h-0">
          {/* 左侧栏 - col-span-3: 分类 + 数据 */}
          <div className="hidden lg:flex min-w-0 col-span-3 flex-col gap-5 lg:h-full lg:min-h-0">
            <div className="bg-white rounded-xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] p-3 flex-1 min-h-0 overflow-y-auto">
              <CategoryTree
                categories={selectedProject.categories}
                equipment={selectedProject.equipment}
                expandedCategories={expandedCategories}
                onToggleCategory={handleToggleCategory}
                onAddCategory={handleAddCategory}
                onDeleteCategory={handleDeleteCategory}
                onUpdateCategoryName={handleUpdateCategoryName}
              />
            </div>
            <div className="bg-white rounded-xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] p-4 shrink-0">
              <p className="text-base font-semibold text-neutral-900 tracking-tight mb-3">数据</p>
              {renderDataControls()}
            </div>
          </div>
          {/* 中间栏 - col-span-6: 分类分组装备列表 */}
          <div className="min-w-0 col-span-12 lg:col-span-6 lg:h-full lg:min-h-0 lg:overflow-y-auto lg:pr-1">
            {/* 移动端顶栏 */}
            <div className="mobile-toolbar lg:hidden flex items-center justify-between gap-2 bg-white rounded-xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] p-4 mb-4 sticky top-0 z-40">
              <div className="flex items-center gap-2.5 min-w-0">
                <div className="w-9 h-9 rounded-lg bg-neutral-900 flex items-center justify-center flex-shrink-0">
                  <Package size={18} className="text-white" />
                </div>
                {renderProjectTitle('text-base font-semibold tracking-tight text-neutral-900', 'mobile')}
              </div>
              <Button
                onClick={() => setShowMobileMenu(true)}
                variant="ghost"
                size="icon"
                className="rounded-lg flex-shrink-0"
                title="打开菜单"
              >
                <Menu size={20} />
              </Button>
            </div>

            <CategorizedEquipmentList
              categories={selectedProject.categories}
              equipment={selectedProject.equipment}
              onAddEquipment={(catId) => setPickerCategoryId(catId)}
              onUpdateEquipment={handleUpdateEquipment}
              onDeleteEquipment={handleDeleteEquipment}
              onAddCategory={handleQuickAddCategory}
              onUpdateCategoryName={handleUpdateCategoryName}
              onStarEquipment={handleAddToLibrary}
              libraryNames={new Set(library.map((l) => (l.name || '').trim().toLowerCase()))}
            />

            {/* 移动端：统计与饼图（桌面在右栏显示） */}
            <div className="lg:hidden mt-4">
              <WeightChart
                equipment={selectedProject.equipment}
                categories={selectedProject.categories}
              />
            </div>
          </div>

          {/* 右侧栏 - col-span-3: 统计与饼图 */}
          <div className="hidden lg:flex min-w-0 col-span-3 flex-col gap-4 lg:h-full lg:min-h-0 lg:overflow-y-auto">
            <WeightChart
              equipment={selectedProject.equipment}
              categories={selectedProject.categories}
            />
          </div>
          </div>
        </div>
      )}

    {/* 移动端侧边栏 */}
    <Dialog open={showMobileMenu} onOpenChange={setShowMobileMenu}>
        <DialogContent className="mobile-menu-panel block p-4" aria-describedby={undefined}>
          <DialogHeader className="text-left">
            <DialogTitle className="text-lg font-semibold tracking-tight">菜单</DialogTitle>
          </DialogHeader>

          <div className="mt-3">{renderAuthControl()}</div>

          {/* 项目切换 */}
          <div className="mt-4">
            <ProjectSelector
              projects={projects}
              selectedProjectId={selectedProjectId}
              onSelectProject={(id) => {
                setSelectedProjectId(id);
                setShowMobileMenu(false);
              }}
            />
          </div>

          {/* 分类树（主功能） */}
          {selectedProject && (
            <div className="mt-5">
              <div className="space-y-0.5">
                <CategoryTree
                  categories={selectedProject.categories}
                  equipment={selectedProject.equipment}
                  expandedCategories={expandedCategories}
                  onToggleCategory={handleToggleCategory}
                  onAddCategory={handleAddCategory}
                  onDeleteCategory={handleDeleteCategory}
                  onUpdateCategoryName={handleUpdateCategoryName}
                />
              </div>
            </div>
          )}

          {selectedProject && (
            <div className="mt-5 border-t border-neutral-200 pt-4">
              <p className="text-xs font-semibold text-neutral-700 mb-3">数据</p>
              {renderDataControls()}
            </div>
          )}

          {/* 项目管理（次要，弱化置底） */}
          <div className="mt-6 pt-3 border-t border-neutral-200 flex items-center gap-2">
            <Button
              onClick={() => { setShowProjectForm(true); setShowMobileMenu(false); }}
              variant="outline"
              size="sm"
              className="flex-1 text-xs h-8"
            >
              <Plus size={14} className="mr-1" />
              新建项目
            </Button>
            {selectedProject && (
              <Button
                onClick={() => {
                  handleDeleteProject(selectedProject.id);
                  setShowMobileMenu(false);
                }}
                variant="ghost"
                size="sm"
                className="text-xs h-8 text-neutral-400 hover:text-red-600 hover:bg-red-50"
              >
                <Trash2 size={14} className="mr-1" />
                删除
              </Button>
            )}
          </div>
        </DialogContent>
      </Dialog>

      {/* 项目表单对话框 */}
      {showProjectForm && (
        <ProjectForm
          onSubmit={handleAddProject}
          onCancel={() => setShowProjectForm(false)}
        />
      )}

      {/* 登录 / 注册 */}
      <AuthDialog open={showAuth} onOpenChange={setShowAuth} onAuthed={handleAuthed} />

      {/* 添加装备:新建空白 / 从常用装备复用 */}
      {pickerCategoryId && selectedProject && (
        <LibraryPicker
          categoryName={findCategoryName(selectedProject.categories, pickerCategoryId) || '分类'}
          library={library}
          existingNames={
            new Set(
              selectedProject.equipment
                .filter((e) => e.categoryId === pickerCategoryId)
                .map((e) => (e.name || '').trim().toLowerCase())
            )
          }
          onCreateBlank={() => {
            handleAddEquipmentInline(pickerCategoryId);
            setPickerCategoryId(null);
          }}
          onReuse={(libItem) => handleReuseFromLibrary(pickerCategoryId, libItem)}
          onRemove={handleRemoveFromLibrary}
          onClose={() => setPickerCategoryId(null)}
        />
      )}

      {/* Toast 通知 */}
      <Toaster
        position="bottom-right"
        richColors
        theme="light"
        toastOptions={{
          classNames: {
            toast: 'group toast group-[.toaster]:bg-white group-[.toaster]:text-neutral-900 group-[.toaster]:border group-[.toaster]:border-neutral-200',
            description: 'group-[.toast]:text-neutral-500',
            actionButton: 'group-[.toast]:bg-neutral-900 group-[.toast]:text-white',
            cancelButton: 'group-[.toast]:bg-neutral-100 group-[.toast]:text-neutral-900',
          },
        }}
      />
    </div>
  );
}
