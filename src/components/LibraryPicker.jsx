import React, { useState } from 'react';
import { Plus, X, Search, Package, Trash2 } from 'lucide-react';
import { Button } from './Button';
import { formatMoney } from '../lib/utils';

// 添加装备到某分类的弹窗:新建空白 / 从常用装备(收藏库)复用。
export default function LibraryPicker({
  categoryName,
  library = [],
  existingNames, // Set<string> 该分类已有装备名(小写),用于标「已在此分类」
  onCreateBlank,
  onReuse,
  onRemove,
  onClose,
}) {
  const [q, setQ] = useState('');
  const kw = q.trim().toLowerCase();
  const list = library
    .filter((l) => !kw || (l.name || '').toLowerCase().includes(kw))
    .slice()
    .sort((a, b) => (a.name || '').localeCompare(b.name || ''));

  return (
    <div
      className="fixed inset-0 bg-black/40 backdrop-blur-sm z-50 flex items-center justify-center p-4"
      onClick={onClose}
    >
      <div
        className="bg-white rounded-xl shadow-2xl w-full max-w-md border border-neutral-200 max-h-[85vh] flex flex-col"
        onClick={(e) => e.stopPropagation()}
      >
        {/* 头部 */}
        <div className="flex items-center justify-between px-5 py-4 border-b border-neutral-200 flex-shrink-0">
          <h2 className="text-base font-semibold tracking-tight text-neutral-900 truncate">
            添加装备到「{categoryName}」
          </h2>
          <button
            onClick={onClose}
            className="text-neutral-400 hover:text-neutral-900 p-1 rounded-md hover:bg-neutral-100 flex-shrink-0"
            title="关闭"
          >
            <X size={18} />
          </button>
        </div>

        <div className="p-5 flex flex-col gap-4 overflow-y-auto">
          {/* 新建空白装备 */}
          <Button onClick={onCreateBlank} className="w-full justify-center">
            <Plus size={16} className="mr-1.5" />
            新建空白装备
          </Button>

          {/* 常用装备 */}
          <div>
            <div className="flex items-center justify-between mb-2">
              <p className="text-xs font-semibold text-neutral-700">从常用装备添加</p>
              <span className="text-xs text-neutral-400">{library.length} 件</span>
            </div>

            {library.length > 0 && (
              <div className="relative mb-2">
                <Search size={14} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-neutral-400" />
                <input
                  value={q}
                  onChange={(e) => setQ(e.target.value)}
                  placeholder="搜索常用装备"
                  className="w-full h-9 pl-8 pr-2 text-sm rounded-md border border-neutral-300 bg-white text-neutral-900 focus:outline-none focus:ring-2 focus:ring-neutral-900/15 focus:border-neutral-400"
                />
              </div>
            )}

            {library.length === 0 ? (
              <div className="text-center py-6 px-4 border border-dashed border-neutral-200 rounded-lg">
                <Package size={22} className="text-neutral-300 mx-auto mb-2" />
                <p className="text-xs text-neutral-500 leading-relaxed">
                  还没有常用装备。<br />在装备行点 ☆ 收藏，下次就能一键复用。
                </p>
              </div>
            ) : list.length === 0 ? (
              <p className="text-xs text-neutral-400 text-center py-4">没有匹配「{q}」的常用装备</p>
            ) : (
              <div className="space-y-1.5 max-h-[40vh] overflow-y-auto">
                {list.map((l) => {
                  const already =
                    existingNames && existingNames.has((l.name || '').trim().toLowerCase());
                  return (
                    <div
                      key={l.id}
                      className="flex items-center gap-2 rounded-lg border border-neutral-200 bg-neutral-50 pl-3 pr-1.5 py-2"
                    >
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 min-w-0">
                          <span className="text-sm font-medium text-neutral-900 truncate">{l.name}</span>
                          {already && (
                            <span className="text-[10px] text-neutral-400 flex-shrink-0 whitespace-nowrap">
                              已在此分类
                            </span>
                          )}
                        </div>
                        <div className="text-xs text-neutral-400 tabular-nums mt-0.5">
                          {l.weight != null ? `${l.weight} kg` : '— kg'} · ¥{formatMoney(l.price)}
                        </div>
                      </div>
                      <button
                        onClick={() => onReuse(l)}
                        disabled={already}
                        className={`flex-shrink-0 h-8 px-2.5 rounded-md text-xs font-medium flex items-center gap-1 ${
                          already ? 'text-neutral-300 cursor-default' : 'text-neutral-700 hover:bg-neutral-200'
                        }`}
                        title={already ? '已在此分类' : '添加到此分类'}
                      >
                        <Plus size={14} />
                        添加
                      </button>
                      <button
                        onClick={() => onRemove(l.id)}
                        className="flex-shrink-0 h-8 w-8 flex items-center justify-center rounded-md text-neutral-400 hover:text-red-600 hover:bg-red-50"
                        title="从常用装备移除"
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
