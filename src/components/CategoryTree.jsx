import React, { useState } from 'react';
import { ChevronDown, Plus, Trash2, Pencil } from 'lucide-react';
import { Button } from './Button';
import CategoryForm from './CategoryForm';
import { formatMoney } from '../lib/utils';

export default function CategoryTree({
  categories,
  equipment = [],
  expandedCategories,
  onToggleCategory,
  onAddCategory,
  onDeleteCategory,
  onUpdateCategoryName,
}) {
  const [showForm, setShowForm] = useState(false);
  const [parentId, setParentId] = useState(null);
  const [editingId, setEditingId] = useState(null);
  const [editingName, setEditingName] = useState('');

  const commitRename = (categoryId) => {
    if (onUpdateCategoryName && editingName.trim()) {
      onUpdateCategoryName(categoryId, editingName);
    }
    setEditingId(null);
    setEditingName('');
  };

  const handleAddCategory = (categoryName) => {
    onAddCategory(categoryName, parentId);
    setShowForm(false);
    setParentId(null);
  };

  const statsFor = (categoryId) => {
    const items = equipment.filter((e) => e.categoryId === categoryId);
    const weight = items.reduce((s, e) => s + (e.weight || 0), 0);
    const price = items.reduce((s, e) => s + (e.price || 0), 0);
    return { weight, price };
  };

  const renderCategory = (category, level = 0) => {
    const hasChildren = category.children && category.children.length > 0;
    const isExpanded = expandedCategories[category.id];
    const isEditing = editingId === category.id;
    const { weight, price } = statsFor(category.id);

    return (
      <div key={category.id}>
        <div
          className="min-w-0 flex flex-wrap items-center gap-1 px-2 py-2 rounded-lg bg-neutral-50 border border-neutral-200"
        >
          {hasChildren ? (
            <button
              onClick={() => onToggleCategory(category.id)}
              className="flex-shrink-0 flex h-11 w-11 items-center justify-center rounded-md hover:bg-neutral-200"
              aria-expanded={!!isExpanded}
              title={isExpanded ? '收起' : '展开'}
            >
              <ChevronDown
                size={16}
                className={`transition-transform text-neutral-400 ${isExpanded ? '' : '-rotate-90'}`}
              />
            </button>
          ) : (
            <div className="w-1 flex-shrink-0" />
          )}

          <div className="grow basis-28 min-w-0 flex flex-col gap-1">
            {isEditing ? (
              <input
                className="w-full bg-white border border-neutral-400 rounded px-2 py-1 text-sm text-neutral-900 focus:outline-none focus:ring-2 focus:ring-neutral-900/15"
                value={editingName}
                aria-label="分类名称"
                onChange={(e) => setEditingName(e.target.value)}
                onBlur={() => commitRename(category.id)}
                onKeyDown={(e) => {
                  if (e.nativeEvent.isComposing) return;
                  if (e.key === 'Enter') commitRename(category.id);
                  if (e.key === 'Escape') {
                    setEditingId(null);
                    setEditingName('');
                  }
                }}
                autoFocus
              />
            ) : (
              <>
                <span className="min-w-0 text-sm font-medium text-neutral-800 break-words">{category.name}</span>
                <span className="flex flex-wrap items-baseline gap-x-2 text-[11px] text-neutral-500 tabular-nums break-all">
                  <span>{weight.toFixed(1)} kg</span>
                  <span>¥{formatMoney(price)}</span>
                </span>
              </>
            )}
          </div>

          {!isEditing && (
            <div className="flex items-center gap-1 flex-shrink-0 ml-auto">
              {onUpdateCategoryName && (
                <button
                  className="h-11 w-11 flex items-center justify-center rounded-md text-neutral-500 hover:bg-neutral-200 active:bg-neutral-200"
                  onClick={() => {
                    setEditingId(category.id);
                    setEditingName(category.name);
                  }}
                  title="重命名"
                >
                  <Pencil size={15} />
                </button>
              )}
              <button
                className="h-11 w-11 flex items-center justify-center rounded-md text-neutral-400 hover:bg-red-50 hover:text-red-600 active:bg-red-50 active:text-red-600"
                onClick={() => onDeleteCategory(category.id)}
                title="删除分类"
              >
                <Trash2 size={15} />
              </button>
            </div>
          )}
        </div>

        {isExpanded && hasChildren && (
          <div className="mt-1.5 space-y-1.5 pl-2 min-w-0">
            {category.children.map((child) => renderCategory(child, level + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-3 px-1">
        <h2 className="text-xs font-semibold text-neutral-700 tracking-tight">分类</h2>
        <Button
          size="sm"
          className="h-7 px-2.5"
          onClick={() => {
            setParentId(null);
            setShowForm(true);
          }}
          title="添加分类"
        >
          <Plus size={14} className="mr-1" />
          <span className="text-xs">添加分类</span>
        </Button>
      </div>

      {showForm && (
        <CategoryForm
          onSubmit={handleAddCategory}
          onCancel={() => {
            setShowForm(false);
            setParentId(null);
          }}
        />
      )}

      <div className="space-y-1.5">
        {categories.length === 0 ? (
          <p className="text-neutral-400 text-xs py-2 px-1">点击「添加」创建分类</p>
        ) : (
          categories.map((category) => renderCategory(category))
        )}
      </div>
    </div>
  );
}
