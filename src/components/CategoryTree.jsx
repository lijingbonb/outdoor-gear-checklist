import React, { useState } from 'react';
import { ChevronDown, Plus, Trash2, Pencil } from 'lucide-react';
import { Button } from './Button';
import CategoryForm from './CategoryForm';
import PriceValue from './PriceValue';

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
          className={`w-full flex items-center gap-1.5 px-2 py-2.5 rounded-lg bg-neutral-50 border border-neutral-200 ${
            level > 0 ? 'ml-3' : ''
          }`}
        >
          {hasChildren ? (
            <button
              onClick={() => onToggleCategory(category.id)}
              className="flex-shrink-0 flex items-center p-1 -m-1"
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

          <div className="flex-1 min-w-0 flex items-center gap-2">
            {isEditing ? (
              <input
                className="w-full bg-white border border-neutral-400 rounded px-2 py-1 text-sm text-neutral-900 focus:outline-none focus:ring-2 focus:ring-neutral-900/15"
                value={editingName}
                onChange={(e) => setEditingName(e.target.value)}
                onBlur={() => commitRename(category.id)}
                onKeyDown={(e) => {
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
                <span className="flex-1 min-w-0 text-sm font-medium text-neutral-800 truncate">{category.name}</span>
                <span className="flex items-baseline gap-1.5 flex-shrink-0 text-[11px] text-neutral-400 tabular-nums">
                  <span className="w-12 text-right whitespace-nowrap flex-shrink-0">{weight.toFixed(1)} kg</span>
                  <PriceValue value={price} />
                </span>
              </>
            )}
          </div>

          {!isEditing && (
            <div className="flex items-center gap-1 flex-shrink-0">
              {onUpdateCategoryName && (
                <button
                  className="h-8 w-8 flex items-center justify-center rounded-md text-neutral-500 hover:bg-neutral-200 active:bg-neutral-200"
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
                className="h-8 w-8 flex items-center justify-center rounded-md text-neutral-400 hover:bg-red-50 hover:text-red-600 active:bg-red-50 active:text-red-600"
                onClick={() => onDeleteCategory(category.id)}
                title="删除分类"
              >
                <Trash2 size={15} />
              </button>
            </div>
          )}
        </div>

        {isExpanded && hasChildren && (
          <div className="mt-1.5 space-y-1.5">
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
