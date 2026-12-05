import React from 'react';
import { Trash2, Plus, Package, Weight, DollarSign, FileText, Edit2 } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from './Card';
import { Button } from './Button';
import { Badge } from './Badge';

export default function EquipmentList({
  equipment,
  categories,
  selectedCategoryId,
  onAddEquipment,
  onDeleteEquipment,
  onOpenAddForm,
  onEditEquipment,
}) {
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
    return findCategory(categories) || '未分类';
  };

  const getEquipmentCountByCategory = (catId) => {
    return equipment.filter((item) => item.categoryId === catId).length;
  };

  const selectedCategoryName = selectedCategoryId ? getCategoryName(selectedCategoryId) : null;
  const filteredEquipment = selectedCategoryId
    ? equipment.filter((item) => item.categoryId === selectedCategoryId)
    : equipment;

  const EquipmentItem = ({ item }) => (
    <div className="flex items-center justify-between p-4 rounded-lg hover:bg-neutral-50 transition-colors group">
      <div className="flex items-start gap-3 flex-1 min-w-0">
        <div className="pt-0.5 flex-shrink-0">
          <Package size={16} className="text-neutral-400" />
        </div>

        <div className="flex-1 min-w-0">
          <h4 className="font-semibold text-sm tracking-tight text-neutral-900 leading-snug mb-1.5">
            {item.name}
          </h4>
          <div className="flex flex-wrap items-center gap-2.5 text-xs text-neutral-500">
            {item.weight && (
              <span className="flex items-center gap-1.5">
                <Weight size={12} className="text-neutral-400" />
                <span className="font-medium">{item.weight} kg</span>
              </span>
            )}
            {item.price && (
              <span className="flex items-center gap-1.5">
                <DollarSign size={12} className="text-neutral-400" />
                <span className="font-medium">¥{item.price}</span>
              </span>
            )}
            {categories.length > 0 && (
              <Badge variant="secondary" size="xs" className="ml-auto">
                {getCategoryName(item.categoryId)}
              </Badge>
            )}
          </div>
          {item.notes && (
            <p className="text-xs text-neutral-500 mt-2 line-clamp-2 flex items-start gap-1.5">
              <FileText size={12} className="text-neutral-400 flex-shrink-0 mt-0.5" />
              <span>{item.notes}</span>
            </p>
          )}
        </div>
      </div>

      <div className="flex gap-1 ml-3 flex-shrink-0 opacity-0 group-hover:opacity-100 transition-opacity">
        <Button
          onClick={() => onEditEquipment(item)}
          variant="ghost"
          size="sm"
          className="h-6 w-6 p-0 text-neutral-400 hover:text-neutral-700 hover:bg-neutral-100"
          title="编辑"
        >
          <Edit2 size={14} />
        </Button>
        <Button
          onClick={() => {
            if (window.confirm(`确定要删除"${item.name}"吗？`)) {
              onDeleteEquipment(item.id);
            }
          }}
          variant="ghost"
          size="sm"
          className="h-6 w-6 p-0 text-neutral-400 hover:text-red-600 hover:bg-red-50"
          title="删除"
        >
          <Trash2 size={14} />
        </Button>
      </div>
    </div>
  );

  return (
    <Card>
      <CardHeader className="pb-4 flex-row items-center justify-between space-y-0 border-b border-neutral-200">
        <CardTitle className="text-lg font-semibold tracking-tight text-neutral-900 flex items-center gap-2">
          <Package size={20} className="text-neutral-400" />
          <span>
            装备列表
            {selectedCategoryName && ` - ${selectedCategoryName}`}
            {' '}({filteredEquipment.length})
          </span>
        </CardTitle>
        <Button
          onClick={() => onOpenAddForm(selectedCategoryId)}
          className="h-8 text-xs"
        >
          <Plus size={14} className="mr-1" />
          添加装备
        </Button>
      </CardHeader>

      <CardContent className="pt-4">
        {categories.length === 0 ? (
          <div className="rounded-lg border-2 border-dashed border-neutral-300 p-8 text-center bg-neutral-50">
            <p className="text-sm font-semibold tracking-tight text-neutral-900 mb-1">还没有分类</p>
            <p className="text-xs text-neutral-500">
              请在左侧侧边栏添加分类来开始
            </p>
          </div>
        ) : filteredEquipment.length === 0 ? (
          <div className="text-center py-8">
            <p className="text-xs text-neutral-500">
              {selectedCategoryId ? `${selectedCategoryName} 分类中还没有装备` : '还没有添加装备'}
            </p>
            <p className="text-xs text-neutral-400 mt-1">点击"+ 添加装备"开始添加</p>
          </div>
        ) : (
          <div className="space-y-2.5">
            {filteredEquipment.map((item) => (
              <EquipmentItem key={item.id} item={item} />
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
