# 户外装备清单 Skill

## 项目描述

一个功能完整的 React 应用，用于管理户外活动的装备清单。支持多项目管理、树形分类系统、装备记录、实时统计和饼图可视化。采用**浅色高级单色风格（OpenAI / ChatGPT 浅色模式）**：极浅灰底 + 纯白卡片 + 近黑文字 + 黑色主按钮 + 极细发丝灰边；饼图用高对比亮色（红/黄/橙/绿/粉等）。

**特点：**
- 📱 项目管理（如：乌孙古道、爬山计划）
- 📁 无限层级树形分类
- 🎯 装备记录（重量、价格、备注）
- 📊 实时总重量统计和分类占比饼图
- 💾 浏览器本地存储持久化
- 🎨 浅色高级单色风格（OpenAI 风）+ Lucide React 图标
- 🔔 Sonner Toast 通知系统
- 📱 移动响应式设计（汉堡菜单）

## 技术栈

- **前端框架**: React 19
- **样式**: Tailwind CSS 3 + shadcn/ui（深色极简主题）
- **打包**: Webpack 5 + Babel 7
- **图表**: Recharts
- **图标**: Lucide React（无 emoji）
- **通知**: Sonner（Toast 系统）
- **组件库**: shadcn/ui（Button, Input, Card, Badge, Select, Dialog 等）
- **本地存储**: useLocalStorage Hook

## 项目结构

```
src/
├── components/
│   ├── Button.jsx          # shadcn/ui Button - 增强状态
│   ├── Input.jsx           # shadcn/ui Input - 专业焦点环
│   ├── Textarea.jsx        # shadcn/ui Textarea
│   ├── Card.jsx            # shadcn/ui Card - 深色风格
│   ├── Badge.jsx           # shadcn/ui Badge - 极简色彩
│   ├── Select.jsx          # shadcn/ui Select
│   ├── Dialog.jsx          # shadcn/ui Dialog - 模态窗口
│   ├── AlertDialog.jsx     # 警告对话框
│   ├── ProjectSelector.jsx # 项目选择器
│   ├── ProjectForm.jsx     # 项目创建表单（模态）
│   ├── CategoryTree.jsx    # 树形分类
│   ├── CategoryForm.jsx    # 分类创建表单
│   ├── EquipmentList.jsx   # 装备列表（递归显示）
│   ├── EquipmentForm.jsx   # 装备创建表单（模态）
│   └── WeightChart.jsx     # 统计和饼图
├── hooks/
│   └── useLocalStorage.js  # 本地存储 Hook
├── lib/
│   └── utils.js            # cn() 工具函数
├── styles/
│   └── globals.css         # 深色极简主题 + Sonner 样式
├── App.jsx                 # 主应用
└── index.js                # 入口文件

public/
└── index.html              # HTML 模板

配置文件:
├── webpack.config.js       # Webpack 配置
├── tailwind.config.js      # Tailwind 配置（深色主题）
├── postcss.config.js       # PostCSS 配置
├── jsconfig.json           # 路径别名配置
└── package.json
```

## 核心功能流程

### 1. 创建项目
- 点击"新建项目"按钮
- 模态窗口弹出
- 输入项目名称
- 成功提示显示（Sonner Toast）
- 自动保存到 LocalStorage

### 2. 管理分类
- 在左侧侧边栏创建分类
- 支持无限嵌套子分类
- 右侧立即实时显示分类卡片
- 展开/收起子分类

### 3. 添加装备
- 鼠标悬停在分类卡片，点击"添加"按钮
- 分类已自动选中
- 填写：装备名称、重量、价格、备注
- 数据实时保存
- 成功提示（Toast）

### 4. 统计和可视化
- 右侧显示实时统计：总重量、总金额、装备数量、平均重量
- 交互式饼图显示各分类重量占比
- 支持鼠标悬停查看详细百分比

## 设计特点

### 浅色高级单色风格（OpenAI / ChatGPT 浅色模式）
- 极浅灰页面底 (#f7f7f8) + 纯白卡片 (#ffffff)
- 近黑文字 (#171717) + 发丝灰边 (#e5e5e5)
- 单色强调：黑色主按钮 (bg-neutral-900) + 白字
- 无渐变、无玻璃态、无过度装饰，专注内容和交互

### 语义化色彩系统
- **主操作（单色）** 黑底白字 (neutral-900) - 主要 CTA
- **灰色** (neutral-400/500) - 次要文字、禁用状态
- **饼图高对比亮色** - 红 #ef4444 / 琥珀 #f59e0b / 黄 #facc15 / 橙 #f97316 / 绿 #10b981 / 粉 #ec4899 / 紫 #a855f7 / 青柠 #84cc16 / 玫红 #fb7185（避免蓝/深蓝）
- **绿色** - 成功；**红色** - 错误/删除；**黄色** - 警告

### 右栏统计布局
- **饼图（分类占比）置顶**，统计卡片在下方

### 专业 Toast 通知
- Sonner 库 + shadcn/ui 风格
- 4 种类型：成功、错误、信息、警告
- 自动消失
- 深色主题适配

### 所有交互使用 Lucide React 图标
- Package - 装备
- Weight - 重量
- DollarSign - 价格
- FileText - 备注
- Plus - 添加
- Trash2 - 删除
- Menu - 菜单
- 等等...

### 响应式设计
- 桌面（md+）：固定侧边栏 + 主内容区
- 移动（<md）：汉堡菜单 + Sheet 抽屉
- 所有组件都能自适应

## 本地存储架构
存储的数据结构：
```javascript
{
  projects: [
    {
      id: timestamp,
      name: "项目名称",
      categories: [{ id, name, parentId, children: [] }],
      equipment: [{ id, categoryId, name, weight, price, notes }],
      createdAt: ISO string
    }
  ],
  selectedProjectId: id,
  expandedCategories: { categoryId: boolean }
}
```

## 开发命令

```bash
# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 构建生产版本
npm run build
```

## 端口和访问

- 开发服务器: `http://localhost:3500`（见 webpack.config.js devServer.port）
- 支持热重载（HMR）
- 注意：修改 `tailwind.config.js` 后需重启 dev server 才能可靠生效

## 浏览器兼容性

- Chrome/Edge 90+
- Firefox 88+
- Safari 14+

## 已安装的 shadcn/ui 组件

- **Button** - 极简风格，支持 6 种变体
- **Input** - 深色专业焦点环
- **Textarea** - 多行文本框
- **Card** - 深色卡片，极简边框
- **Badge** - 4 种变体（default, secondary, destructive, success）
- **Select** - 下拉选择框
- **Dialog** - 模态对话框
- **AlertDialog** - 警告对话框

## 导入路径约定

所有 shadcn/ui 组件使用相对路径导入：
```javascript
import { Button } from './Button'
import { Input } from './Input'
import { Card, CardHeader, CardTitle } from './Card'
```

工具函数：
```javascript
import { cn } from '@/lib/utils'
```

## 常见任务

### 添加新的 shadcn/ui 组件
1. 使用 shadcn/ui CLI（如果可用）
2. 或手动从 shadcn/ui 官网复制组件代码
3. 更新导入路径为相对路径

### 修改主题颜色
编辑 `src/styles/globals.css` 中的 CSS 变量：
```css
:root {
  --primary: #3B82F6;
  --background: #0F0F1E;
  /* 等等... */
}
```

### 添加 Toast 通知
```javascript
import { toast } from 'sonner';

toast.success('成功消息');
toast.error('错误消息');
toast.info('信息消息');
toast.warning('警告消息');
```

### 调整布局
- 左侧侧边栏：`w-72`（288px）
- 响应式网格：`lg:col-span-2` 和 `lg:col-span-1`
- 移动菜单：`md:hidden` 显示，`hidden md:flex` 隐藏

## 已知限制

- Bundle 大小约 721 KiB（由于 shadcn/ui、Recharts、Sonner）
- 本地存储容量限制（通常 5-10 MB）
- 浏览器关闭后数据需要手动导出备份

## 未来改进方向

- [ ] 导出/导入装备列表（CSV/JSON）
- [ ] 云端同步
- [ ] 打包检查清单
- [ ] 分享功能
- [ ] 拖拽排序
- [ ] 装备编辑功能

## 快速参考

**数据存储位置**: `window.localStorage`  
**主要状态管理**: useLocalStorage Hook  
**UI 框架**: shadcn/ui + Tailwind CSS  
**主题风格**: 深色极简（类似 ChatGPT）  
**通知系统**: Sonner Toast  
**图表库**: Recharts (PieChart)  
**图标库**: Lucide React（无 emoji）  
**开发服务器**: Webpack DevServer (端口 3501)

---

创建日期: 2026-06-28  
最后更新: 2026-06-28  
设计风格: 深色极简专业
