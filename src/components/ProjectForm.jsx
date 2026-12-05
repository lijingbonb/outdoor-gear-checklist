import React, { useState } from 'react';
import { Button } from './Button';
import { Input } from './Input';
import { X, Package, AlertCircle } from 'lucide-react';

export default function ProjectForm({ onSubmit, onCancel }) {
  const [projectName, setProjectName] = useState('');
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!projectName.trim()) {
      setError('项目名称不能为空');
      return;
    }

    setIsSubmitting(true);
    try {
      onSubmit(projectName);
      setProjectName('');
      setError('');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 bg-black/40 backdrop-blur-sm flex items-center justify-center z-50 animate-in">
      <div className="bg-white rounded-xl shadow-2xl p-6 max-w-md w-full mx-4 border border-neutral-200 animate-scale-in">
        <div className="flex justify-between items-center mb-6">
          <h2 className="text-headline-lg font-bold text-neutral-900 flex items-center gap-2">
            <Package size={24} className="text-neutral-500" />
            <span>新建项目</span>
          </h2>
          <button
            onClick={onCancel}
            className="text-neutral-500 hover:text-neutral-900 transition-smooth rounded-lg p-1.5 hover:bg-neutral-100 flex-shrink-0"
            title="关闭"
            disabled={isSubmitting}
          >
            <X size={20} />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-5">
          <div>
            <label className="block text-label-lg font-semibold text-neutral-800 mb-2">
              项目名称
            </label>
            <p className="text-body-sm text-neutral-500 mb-3">
              例如：乌孙古道、爬山计划、骑行环游
            </p>
            <Input
              value={projectName}
              onChange={(e) => {
                setProjectName(e.target.value);
                if (error) setError('');
              }}
              placeholder="输入项目名称..."
              autoFocus
              disabled={isSubmitting}
              maxLength={50}
            />
            {error && (
              <p className="text-red-600 text-body-sm mt-2 font-medium flex items-center gap-1.5">
                <AlertCircle size={16} className="flex-shrink-0" />
                <span>{error}</span>
              </p>
            )}
          </div>

          <div className="flex gap-3 pt-2">
            <Button
              type="submit"
              className="flex-1"
              disabled={isSubmitting || !projectName.trim()}
            >
              {isSubmitting ? '创建中...' : '创建项目'}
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
