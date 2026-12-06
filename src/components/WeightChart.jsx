import React, { useMemo } from 'react';
import { PieChart as RechartsPieChart, Pie, Cell, Tooltip, ResponsiveContainer } from 'recharts';
import { Scale, DollarSign, PieChart } from 'lucide-react';

// 高对比亮色板（抢眼，无蓝/深蓝）：红、琥珀、黄、橙、绿、粉、紫、青柠、玫红
const COLORS = [
  '#ef4444', // red
  '#f59e0b', // amber
  '#facc15', // yellow
  '#f97316', // orange
  '#10b981', // emerald
  '#ec4899', // pink
  '#a855f7', // violet
  '#84cc16', // lime
  '#fb7185', // rose
];

export default function WeightChart({ equipment, categories }) {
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

  const stats = useMemo(() => {
    const totalWeight = equipment.reduce((sum, item) => sum + (item.weight || 0), 0);
    const totalPrice = equipment.reduce((sum, item) => sum + (item.price || 0), 0);
    const itemCount = equipment.length;

    const categoryWeights = {};
    equipment.forEach((item) => {
      const categoryName = getCategoryName(item.categoryId);
      if (!categoryWeights[categoryName]) {
        categoryWeights[categoryName] = 0;
      }
      categoryWeights[categoryName] += item.weight || 0;
    });

    const chartData = Object.entries(categoryWeights)
      .map(([name, value]) => ({
        name,
        value: parseFloat(value.toFixed(2)),
      }))
      .filter((d) => d.value > 0)
      .sort((a, b) => b.value - a.value);

    return { totalWeight, totalPrice, itemCount, chartData };
  }, [equipment, categories]);

  const CustomTooltip = ({ active, payload }) => {
    if (active && payload && payload[0]) {
      const { name, value } = payload[0];
      const percentage = stats.totalWeight > 0
        ? ((value / stats.totalWeight) * 100).toFixed(1)
        : 0;
      return (
        <div className="bg-white rounded-lg p-3 text-xs shadow-lg border border-neutral-200">
          <p className="font-semibold text-neutral-900 tracking-tight">{name}</p>
          <p className="text-neutral-900 font-bold">{value.toFixed(2)} kg</p>
          <p className="text-neutral-500">{percentage}%</p>
        </div>
      );
    }
    return null;
  };

  if (equipment.length === 0) {
    return (
      <div className="bg-white rounded-xl border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)] p-8 text-center md:h-full flex flex-col items-center justify-center">
        <div className="w-12 h-12 rounded-full bg-neutral-100 flex items-center justify-center mx-auto mb-3">
          <PieChart size={22} className="text-neutral-400" />
        </div>
        <p className="text-sm font-medium text-neutral-700 mb-1">还没有统计数据</p>
        <p className="text-xs text-neutral-500 leading-relaxed">
          添加装备后，<br />这里显示总重量、金额与分类占比
        </p>
      </div>
    );
  }

  return (
    <div className="weight-chart min-w-0 flex flex-col gap-3.5">
      {/* 总重量 + 总金额（露在最上面） */}
      <div className="stats-summary grid grid-cols-2 gap-3">
        <div className="bg-white border border-neutral-200 rounded-xl p-3.5 shadow-[0_1px_2px_rgba(0,0,0,0.04)]">
          <div className="flex items-center gap-1.5 mb-1.5">
            <Scale size={14} className="text-neutral-400" />
            <p className="text-xs font-medium text-neutral-500">总重量</p>
          </div>
          <p className="stat-value text-xl font-bold tracking-tight text-neutral-900 leading-tight">
            {stats.totalWeight.toFixed(2)}
            <span className="text-xs font-normal text-neutral-400"> kg</span>
          </p>
        </div>
        <div className="bg-white border border-neutral-200 rounded-xl p-3.5 shadow-[0_1px_2px_rgba(0,0,0,0.04)]">
          <div className="flex items-center gap-1.5 mb-1.5">
            <DollarSign size={14} className="text-neutral-400" />
            <p className="text-xs font-medium text-neutral-500">总金额</p>
          </div>
          <p className="stat-value text-xl font-bold tracking-tight text-neutral-900 leading-tight">
            <span className="text-xs font-normal text-neutral-400">¥</span>
            {stats.totalPrice.toFixed(2)}
          </p>
        </div>
      </div>

      {/* 饼图（缩小）+ 圆环中心显示装备数量 */}
      {stats.chartData.length > 0 && (
        <div className="bg-white rounded-xl p-5 border border-neutral-200 shadow-[0_1px_2px_rgba(0,0,0,0.04)]">
          <h2 className="text-base font-semibold tracking-tight text-neutral-900 mb-3 flex items-center gap-2">
            <PieChart size={18} className="text-neutral-400" />
            <span>分类占比</span>
          </h2>
          <div className="relative">
            <ResponsiveContainer width="100%" height={180}>
              <RechartsPieChart>
                <Pie
                  data={stats.chartData}
                  cx="50%"
                  cy="50%"
                  labelLine={false}
                  innerRadius={52}
                  outerRadius={75}
                  paddingAngle={2}
                  stroke="#ffffff"
                  strokeWidth={2}
                  dataKey="value"
                >
                  {stats.chartData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip content={<CustomTooltip />} />
              </RechartsPieChart>
            </ResponsiveContainer>
            {/* 圆环中心：装备数量 */}
            <div className="absolute inset-0 flex flex-col items-center justify-center pointer-events-none">
              <span className="text-2xl font-bold text-neutral-900 leading-none">{stats.itemCount}</span>
              <span className="text-[11px] text-neutral-400 mt-1">件装备</span>
            </div>
          </div>

          {/* 分类详情：两列网格,每格上名字下数据 */}
          <div className="mt-5">
            <p className="text-xs font-semibold text-neutral-700 mb-2">分类详情</p>
            <div className="stats-details grid grid-cols-2 gap-2">
              {stats.chartData.map((item, idx) => (
                <div
                  key={item.name}
                  className="p-2.5 bg-neutral-50 border border-neutral-200 rounded-lg hover:border-neutral-300 transition-colors min-w-0"
                >
                  <div className="flex items-center gap-1.5 min-w-0 mb-1.5">
                    <div
                      className="w-2.5 h-2.5 rounded-full flex-shrink-0"
                      style={{ backgroundColor: COLORS[idx % COLORS.length] }}
                    />
                    <span className="text-sm text-neutral-800 truncate font-medium">{item.name}</span>
                  </div>
                  <div className="flex flex-wrap items-baseline gap-1 tabular-nums">
                    <span className="stat-value min-w-0 font-bold text-neutral-900 text-sm tracking-tight">
                      {item.value.toFixed(2)}
                    </span>
                    <span className="text-xs font-normal text-neutral-400">kg</span>
                    <span className="text-neutral-400 text-xs font-medium ml-auto">
                      {((item.value / stats.totalWeight) * 100).toFixed(0)}%
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
