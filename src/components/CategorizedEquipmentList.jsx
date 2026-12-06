import React, { useState } from 'react';
import { Plus, Trash2, Package, AlertCircle, ChevronDown, Star } from 'lucide-react';
import { Button } from './Button';
import { AlertDialog, AlertDialogContent, AlertDialogHeader, AlertDialogTitle, AlertDialogDescription, AlertDialogFooter, AlertDialogCancel, AlertDialogAction } from './AlertDialog';
import { cn, formatMoney } from '../lib/utils';

// 模块级组件：必须放在外部，否则每次 setState 都会重建它，
// 进而卸载/重建其中的 <input>，打断中文输入法并丢失焦点。
function EquipmentItem({ item, editingField, editingValue, onChangeValue, onBeginEdit, onSaveField, onDelete, onStar, starred }) {
  const inputClass =
    'h-7 min-w-0 px-2 rounded-md border border-neutral-300 bg-white text-sm text-neutral-900 shadow-sm focus:outline-none focus:ring-2 focus:ring-neutral-900/15 focus:border-neutral-400';
  const pill = 'rounded-md bg-neutral-50 hover:bg-neutral-100 transition-colors cursor-text';

  const renderEditInput = (field, { type = 'text', step, width, placeholder } = {}) => (
    <input
      type={type}
      step={step}
      inputMode={type === 'number' ? 'decimal' : undefined}
      aria-label={'编辑装备' + ({ name: '名称', notes: '备注', weight: '重量', price: '价格' }[field])}
      value={editingValue}
      placeholder={placeholder}
      autoFocus
      className={cn(inputClass, width)}
      onChange={(e) => onChangeValue(e.target.value)}
      onBlur={() => onSaveField(field)}
      onKeyDown={(e) => {
        if (e.nativeEvent.isComposing) return;
        if (e.key === 'Enter' || e.key === 'Escape') onSaveField(field);
      }}
      onClick={(e) => e.stopPropagation()}
    />
  );

  return (
    <div className="equipment-item group min-w-0 rounded-lg hover:bg-neutral-50 transition-colors px-1 sm:px-3 py-3 sm:py-2 grid grid-cols-[minmax(0,1fr)_auto] gap-2">
      {/* 收藏到常用装备 + 删除：右上角；移动端常显，桌面悬停显示 */}
      <div className="equipment-actions col-start-2 row-start-1 flex items-start gap-1">
      {onStar && (
        <button
          onClick={onStar}
          className={cn(
            'flex h-11 w-11 shrink-0 items-center justify-center rounded transition-all',
            starred
              ? 'text-amber-500 opacity-100'
              : 'text-neutral-400 hover:text-amber-500 opacity-100 lg:opacity-0 lg:group-hover:opacity-100 focus:opacity-100'
          )}
          title={starred ? '已在常用装备' : '收藏到常用装备'}
        >
          <Star size={15} fill={starred ? 'currentColor' : 'none'} />
        </button>
      )}
      <button
        onClick={onDelete}
        className="flex h-11 w-11 shrink-0 items-center justify-center opacity-100 lg:opacity-0 lg:group-hover:opacity-100 focus:opacity-100 transition-opacity text-neutral-400 hover:text-red-600 rounded"
        title="删除"
      >
        <Trash2 size={15} />
      </button>
      </div>

      <div className="contents">
        {/* 名称 +（紧跟）备注：窄屏独占一行 */}
        <div className="equipment-details col-start-1 row-start-1 flex items-start gap-2 min-w-0">
          <Package size={15} className="text-neutral-400 flex-shrink-0" />
          <div className="flex flex-col gap-1 flex-1 min-w-0">
            {editingField === 'name' ? (
              renderEditInput('name', { width: 'w-full sm:flex-1 min-w-0', placeholder: '装备名称' })
            ) : (
              <button
                type="button"
                className={cn('max-w-full text-left font-medium text-sm text-neutral-900 break-words px-1.5 py-0.5', pill)}
                onClick={() => onBeginEdit('name', item.name || '')}
                title="点击编辑名称"
              >
                {item.name || '未命名'}
              </button>
            )}
            {editingField === 'notes' ? (
              renderEditInput('notes', { width: 'w-full sm:flex-1 min-w-0', placeholder: '备注' })
            ) : (
              <button
                type="button"
                className={cn('max-w-full text-left text-xs break-words px-1.5 py-0.5 min-w-0', pill, item.notes ? 'text-neutral-500' : 'text-neutral-400')}
                onClick={() => onBeginEdit('notes', item.notes || '')}
                title="点击编辑备注"
              >
                {item.notes || '添加备注'}
              </button>
            )}
          </div>
        </div>

        <div className="equipment-numbers col-span-2 grid grid-cols-2 items-center gap-2 w-full min-w-0">
          {editingField === 'weight' ? (
            renderEditInput('weight', { type: 'number', step: '0.1', width: 'w-full', placeholder: 'kg' })
          ) : (
            <button
              type="button"
              className={cn('flex flex-wrap items-baseline justify-between gap-x-2 w-full min-w-0 px-2 py-1.5 text-xs text-left', pill)}
              onClick={() => onBeginEdit('weight', item.weight != null ? String(item.weight) : '')}
              title="点击编辑重量"
            >
              <span className="text-neutral-400 flex-shrink-0">重量</span>
              <span className="min-w-0 tabular-nums break-all">
                {item.weight != null ? (
                  <span className="text-neutral-900 font-semibold">
                    {item.weight}
                    <span className="font-normal text-neutral-400"> kg</span>
                  </span>
                ) : (
                  <span className="text-neutral-300">— kg</span>
                )}
              </span>
            </button>
          )}
          {editingField === 'price' ? (
            renderEditInput('price', { type: 'number', step: '0.01', width: 'w-full', placeholder: '¥' })
          ) : (
            <button
              type="button"
              className={cn('flex flex-wrap items-baseline justify-between gap-x-2 w-full min-w-0 px-2 py-1.5 text-xs text-left', pill)}
              onClick={() => onBeginEdit('price', item.price != null ? String(item.price) : '')}
              title="点击编辑价格"
            >
              <span className="text-neutral-400 flex-shrink-0">价格</span>
              <span className="min-w-0 tabular-nums break-all">
                {item.price != null ? (
                  <span className="text-neutral-900 font-semibold">¥{formatMoney(item.price)}</span>
                ) : (
                  <span className="text-neutral-300">¥ —</span>
                )}
              </span>
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

export default function CategorizedEquipmentList({
  categories,
  equipment,
  onAddEquipment,
  onUpdateEquipment,
  onDeleteEquipment,
  onAddCategory,
  onUpdateCategoryName,
  onStarEquipment,
  libraryNames,
}) {
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [editingEquipmentId, setEditingEquipmentId] = useState(null);
  const [editingField, setEditingField] = useState(null);
  const [editingValue, setEditingValue] = useState('');
  const [collapsed, setCollapsed] = useState({});
  const [editingCategoryId, setEditingCategoryId] = useState(null);
  const [editingCategoryName, setEditingCategoryName] = useState('');

  const commitCategoryRename = (categoryId) => {
    if (onUpdateCategoryName && editingCategoryName.trim()) {
      onUpdateCategoryName(categoryId, editingCategoryName);
    }
    setEditingCategoryId(null);
    setEditingCategoryName('');
  };

  const toggleCollapse = (catId) => setCollapsed((c) => ({ ...c, [catId]: !c[catId] }));

  const getEquipmentByCategory = (categoryId) => {
    return equipment.filter((item) => item.categoryId === categoryId);
  };

  const flattenCategories = (cats) => {
    const result = [];
    const traverse = (categories, level = 0) => {
      for (let cat of categories) {
        result.push(cat);
        if (cat.children && cat.children.length > 0) {
          traverse(cat.children, level + 1);
        }
      }
    };
    traverse(cats);
    return result;
  };

  const beginEdit = (item, field, value) => {
    setEditingEquipmentId(item.id);
    setEditingField(field);
    setEditingValue(value);
  };

  const handleSaveField = (item, field, rawValue) => {
    let value;
    if (field === 'weight' || field === 'price') {
      value = rawValue === '' || rawValue == null ? null : parseFloat(rawValue);
      if (Number.isNaN(value)) value = null;
    } else if (field === 'name') {
      value = rawValue.trim() || item.name || '未命名';
    } else {
      value = rawValue.trim() || null;
    }
    if (value !== item[field]) {
      onUpdateEquipment({ ...item, [field]: value });
    }
    setEditingEquipmentId(null);
    setEditingField(null);
  };

  if (categories.length === 0) {
    return (
      <div className="bg-white rounded-xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] p-10 text-center md:h-full flex flex-col items-center justify-center">
        <div className="w-14 h-14 rounded-2xl bg-neutral-100 flex items-center justify-center mx-auto mb-4">
          <Package size={26} className="text-neutral-400" />
        </div>
        <p className="text-base font-semibold tracking-tight text-neutral-900 mb-1.5">先从添加分类开始</p>
        <p className="text-sm text-neutral-500 mb-6 leading-relaxed max-w-xs mx-auto">
          为这次出行建立装备分类（如「背包」「衣物」「炊具」），再往每个分类里添加具体装备
        </p>
        {onAddCategory && (
          <Button onClick={onAddCategory}>
            <Plus size={16} className="mr-1.5" />
            添加第一个分类
          </Button>
        )}
      </div>
    );
  }

  const allCategories = flattenCategories(categories);

  return (
    <>
      <div className="space-y-4">
        {allCategories.map((category) => {
          const categoryEquipment = getEquipmentByCategory(category.id);
          const isCollapsed = collapsed[category.id];

          return (
            <div key={category.id} className="equipment-category min-w-0 bg-white rounded-xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] p-3 sm:p-4">
              {/* 区块头部：chevron 收起/展开；点击分类名可就地改名 */}
              <div className="flex items-center justify-between gap-2 px-1">
                <div className="flex items-center gap-1 min-w-0 flex-1">
                  <button
                    onClick={() => toggleCollapse(category.id)}
                    className="flex items-center justify-center p-1 -ml-1 rounded-md hover:bg-neutral-100 transition-colors flex-shrink-0"
                    title={isCollapsed ? '展开' : '收起'}
                  >
                    <ChevronDown
                      size={16}
                      className={cn('text-neutral-400 transition-transform', isCollapsed && '-rotate-90')}
                    />
                  </button>
                  {onUpdateCategoryName && editingCategoryId === category.id ? (
                    <input
                      aria-label="分类名称"
                      className="flex-1 min-w-0 text-base font-semibold text-neutral-900 bg-white border border-neutral-400 rounded px-2 py-0.5 focus:outline-none focus:ring-2 focus:ring-neutral-900/15"
                      value={editingCategoryName}
                      onChange={(e) => setEditingCategoryName(e.target.value)}
                      onBlur={() => commitCategoryRename(category.id)}
                      onKeyDown={(e) => {
                        if (e.nativeEvent.isComposing) return;
                        if (e.key === 'Enter') commitCategoryRename(category.id);
                        if (e.key === 'Escape') {
                          setEditingCategoryId(null);
                          setEditingCategoryName('');
                        }
                      }}
                      autoFocus
                    />
                  ) : (
                    <h3 className="text-base font-semibold text-neutral-900 min-w-0">
                    <button type="button" className="touch-target block max-w-full truncate text-left hover:text-neutral-600"
                      onClick={() => {
                        if (!onUpdateCategoryName) return;
                        setEditingCategoryId(category.id);
                        setEditingCategoryName(category.name);
                      }}
                      title={onUpdateCategoryName ? '点击重命名分类' : undefined}
                    >
                      {category.name}
                      <span className="ml-2 text-xs font-normal text-neutral-400">
                        ({categoryEquipment.length})
                      </span>
                    </button>
                    </h3>
                  )}
                </div>
                <Button
                  onClick={() => {
                    setCollapsed((c) => ({ ...c, [category.id]: false }));
                    onAddEquipment(category.id);
                  }}
                  className="text-xs h-8 gap-1 flex-shrink-0"
                  size="sm"
                  variant="outline"
                >
                  <Plus size={14} />
                  <span>添加装备</span>
                </Button>
              </div>

              {/* 装备列表（收起时隐藏） */}
              {!isCollapsed && (
                categoryEquipment.length === 0 ? (
                  <button
                    onClick={() => onAddEquipment(category.id)}
                    className="w-full mt-3 text-xs text-neutral-400 hover:text-neutral-600 border border-dashed border-neutral-200 hover:border-neutral-300 rounded-lg py-3 transition-colors"
                  >
                    点击添加第一件装备
                  </button>
                ) : (
                  <div className="space-y-2 mt-3">
                    {categoryEquipment.map((item) => (
                      <EquipmentItem
                        key={item.id}
                        item={item}
                        editingField={editingEquipmentId === item.id ? editingField : null}
                        editingValue={editingValue}
                        onChangeValue={setEditingValue}
                        onBeginEdit={(field, value) => beginEdit(item, field, value)}
                        onSaveField={(field) => handleSaveField(item, field, editingValue)}
                        onDelete={() => setDeleteTarget(item)}
                        onStar={onStarEquipment ? () => onStarEquipment(item) : undefined}
                        starred={libraryNames && libraryNames.has((item.name || '').trim().toLowerCase())}
                      />
                    ))}
                  </div>
                )
              )}
            </div>
          );
        })}
      </div>

      {/* 删除确认弹窗 */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(open) => { if (!open) setDeleteTarget(null); }}>
          <AlertDialogContent className="max-w-sm">
            <AlertDialogHeader className="flex-row items-center gap-3 space-y-0 text-left">
              <div className="flex-shrink-0 w-10 h-10 rounded-full bg-red-50 flex items-center justify-center">
                <AlertCircle className="w-6 h-6 text-red-600" />
              </div>
              <AlertDialogTitle className="font-semibold text-neutral-900 text-base">确认删除</AlertDialogTitle>
            </AlertDialogHeader>
            <AlertDialogDescription>
              此操作不可逆，确定要删除 "<span className="font-medium text-neutral-700">{deleteTarget?.name}</span>" 吗？
            </AlertDialogDescription>
            <AlertDialogFooter className="gap-2">
              <AlertDialogCancel>取消</AlertDialogCancel>
              <AlertDialogAction
                onClick={() => {
                  if (deleteTarget) onDeleteEquipment(deleteTarget.id);
                  setDeleteTarget(null);
                }}
                className="bg-red-600 hover:bg-red-700 text-white font-medium"
              >
                删除
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
