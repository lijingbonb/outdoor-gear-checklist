import React, { useState, useEffect } from 'react';
import { Button } from './Button';
import { Input } from './Input';
import { Textarea } from './Textarea';
import { X, Package, AlertCircle } from 'lucide-react';

// 注意：必须定义在组件外部（模块级）。
// 若定义在 EquipmentForm 内部，每次 setState 重渲染都会生成新的组件引用，
// 导致 React 卸载并重建其中的 <Input>，从而打断中文输入法、并让焦点跳回带 autoFocus 的字段。
function FormField({ label, required, error, children }) {
  return (
    <div>
      <label className="block text-xs font-semibold text-neutral-700 mb-2.5">
        {label}
        {required && <span className="text-red-500 ml-1">*</span>}
      </label>
      {children}
      {error && (
        <p className="text-red-600 text-xs mt-1.5 font-medium flex items-center gap-1.5">
          <AlertCircle size={14} className="flex-shrink-0" />
          <span>{error}</span>
        </p>
      )}
    </div>
  );
}

export default function EquipmentForm({
  onSubmit,
  onCancel,
  editingEquipment = null,
  categories = [],
  defaultCategoryId = null,
  lockCategory = false,
}) {
  const [name, setName] = useState('');
  const [categoryId, setCategoryId] = useState(defaultCategoryId || '');
  const [weight, setWeight] = useState('');
  const [price, setPrice] = useState('');
  const [notes, setNotes] = useState('');
  const [errors, setErrors] = useState({});
  const [isSubmitting, setIsSubmitting] = useState(false);

  useEffect(() => {
    if (editingEquipment) {
      setName(editingEquipment.name || '');
      setCategoryId(editingEquipment.categoryId || '');
      setWeight(editingEquipment.weight ? String(editingEquipment.weight) : '');
      setPrice(editingEquipment.price ? String(editingEquipment.price) : '');
      setNotes(editingEquipment.notes || '');
    } else {
      setCategoryId(defaultCategoryId || '');
    }
  }, [editingEquipment, defaultCategoryId]);

  const getAllCategories = () => {
    const result = [];
    const traverse = (cats) => {
      for (let cat of cats) {
        result.push(cat);
        if (cat.children) {
          traverse(cat.children);
        }
      }
    };
    traverse(categories);
    return result;
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    const newErrors = {};

    if (!name.trim()) {
      newErrors.name = '装备名称不能为空';
    }
    if (weight && isNaN(parseFloat(weight))) {
      newErrors.weight = '重量必须是数字';
    }
    if (price && isNaN(parseFloat(price))) {
      newErrors.price = '价格必须是数字';
    }

    if (Object.keys(newErrors).length > 0) {
      setErrors(newErrors);
      return;
    }

    setIsSubmitting(true);
    try {
      onSubmit({
        name: name.trim(),
        categoryId: parseInt(categoryId),
        weight: weight ? parseFloat(weight) : null,
        price: price ? parseFloat(price) : null,
        notes: notes.trim() || null,
      });

      setName('');
      setCategoryId(defaultCategoryId || '');
      setWeight('');
      setPrice('');
      setNotes('');
      setErrors({});
    } finally {
      setIsSubmitting(false);
    }
  };

  const allCategories = getAllCategories();

  return (
    <div className="fixed inset-0 bg-black/40 backdrop-blur-sm flex items-center justify-center z-50">
      <div className="bg-white rounded-xl shadow-2xl p-6 max-w-md w-full mx-4 border border-neutral-200 max-h-[90vh] overflow-y-auto">
        <div className="flex justify-between items-center mb-6">
          <h2 className="text-lg font-semibold tracking-tight text-neutral-900 flex items-center gap-2">
            <Package size={20} className="text-neutral-400" />
            <span>{editingEquipment ? '编辑装备' : '添加装备'}</span>
          </h2>
          <button
            onClick={onCancel}
            className="text-neutral-500 hover:text-neutral-900 transition-colors rounded-lg p-1.5 hover:bg-neutral-100 flex-shrink-0"
            title="关闭"
            disabled={isSubmitting}
          >
            <X size={20} />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-5">
          {/* 装备名称 */}
          <FormField
            label="装备名称"
            required
            error={errors.name}
          >
            <Input
              value={name}
              onChange={(e) => {
                setName(e.target.value);
                if (errors.name) setErrors({ ...errors, name: null });
              }}
              placeholder="例如：Mountain Hardwear 帐篷"
              autoFocus={!editingEquipment}
              disabled={isSubmitting}
              maxLength={50}
            />
          </FormField>

          {/* 重量 */}
          <FormField
            label="重量 (kg)"
            error={errors.weight}
          >
            <Input
              type="number"
              step="0.1"
              value={weight}
              onChange={(e) => {
                setWeight(e.target.value);
                if (errors.weight) setErrors({ ...errors, weight: null });
              }}
              placeholder="例如：2.5"
              disabled={isSubmitting}
            />
          </FormField>

          {/* 价格 */}
          <FormField
            label="价格 (¥)"
            error={errors.price}
          >
            <Input
              type="number"
              step="0.01"
              value={price}
              onChange={(e) => {
                setPrice(e.target.value);
                if (errors.price) setErrors({ ...errors, price: null });
              }}
              placeholder="例如：2400"
              disabled={isSubmitting}
            />
          </FormField>

          {/* 备注 */}
          <FormField label="备注">
            <Textarea
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              placeholder="例如：4 季帐，支持两人，重量包含支架..."
              className="resize-none"
              disabled={isSubmitting}
              maxLength={200}
            />
          </FormField>

          <div className="flex gap-3 pt-2">
            <Button
              type="submit"
              className="flex-1"
              disabled={isSubmitting || !name.trim()}
            >
              {isSubmitting ? (editingEquipment ? '保存中...' : '添加中...') : (editingEquipment ? '保存装备' : '添加装备')}
            </Button>
            <Button
              type="button"
              onClick={onCancel}
              variant="outline"
              className="flex-1"
              disabled={isSubmitting}
            >
              取消
            </Button>
          </div>
        </form>
      </div>
    </div>
  );
}
