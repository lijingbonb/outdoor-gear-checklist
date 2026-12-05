import React, { useState } from 'react';
import { Button } from './Button';
import { Input } from './Input';
import { AlertCircle } from 'lucide-react';

export default function CategoryForm({ onSubmit, onCancel }) {
  const [categoryName, setcategoryName] = useState('');
  const [error, setError] = useState('');

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!categoryName.trim()) {
      setError('分类名称不能为空');
      return;
    }
    onSubmit(categoryName);
    setcategoryName('');
    setError('');
  };

  return (
    <form onSubmit={handleSubmit} className="mb-4 p-4 bg-neutral-50 rounded-lg border border-neutral-200 space-y-3 animate-slide-in-right">
      <div>
        <label className="text-xs font-semibold text-neutral-700 mb-2 block">
          新建分类
        </label>
        <Input
          value={categoryName}
          onChange={(e) => {
            setcategoryName(e.target.value);
            setError('');
          }}
          placeholder="输入分类名称..."
          className="text-sm"
          autoFocus
        />
        {error && (
          <p className="text-red-600 text-xs mt-2 font-medium flex items-center gap-1.5">
            <AlertCircle size={14} className="flex-shrink-0" />
            <span>{error}</span>
          </p>
        )}
      </div>
      <div className="flex gap-2">
        <Button type="submit" size="sm" className="flex-1 text-xs h-9">
          创建
        </Button>
        <Button type="button" onClick={onCancel} variant="outline" size="sm" className="flex-1 text-xs h-9">
          取消
        </Button>
      </div>
    </form>
  );
}
