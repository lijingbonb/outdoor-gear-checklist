# 户外装备清单应用

一个功能强大的 React 应用，帮助你管理户外活动的装备清单。支持项目管理、树形分类、装备记录、重量统计和饼图可视化。

## 功能特性

✅ **项目管理** - 创建多个项目（如：乌孙古道、爬山计划等）
✅ **树形分类系统** - 支持无限层级嵌套（如：睡眠 > 帐篷、睡袋等）
✅ **装备记录** - 记录装备名称、重量、价格和备注
✅ **装备编辑** - 编辑已添加的装备信息
✅ **数据导出** - 导出为 JSON 和 CSV 格式
✅ **数据导入** - 导入 JSON 格式的备份数据
✅ **实时统计** - 总重量、总价格、装备数量、平均重量
✅ **交互式饼图** - 实时显示各分类重量占比
✅ **本地存储** - 所有数据自动保存到浏览器本地
✅ **Glassmorphism UI** - 现代化玻璃态设计风格

## 快速开始

### 1. 安装依赖
```bash
npm install
```

### 2. 启动开发服务器
```bash
npm run dev
```

应用将在 `http://localhost:3000` 启动

### 3. 构建生产版本
```bash
npm run build
```

## 使用指南

### 1. 创建项目
- 点击"新建项目"按钮
- 输入项目名称（如：乌孙古道）
- 点击"创建"

### 2. 添加分类
- 在"分类"面板中点击"添加分类"
- 输入分类名称（如：衣服、食物、炊具、睡眠）
- 可以点击分类旁的"+"创建子分类

### 3. 添加装备
- 在"装备清单"面板中点击"添加装备"
- 填写装备信息：
  - **名称**：装备的具体名字
  - **重量**：装备的重量（单位：kg）
  - **价格**：装备的价格（单位：¥）
  - **备注**：其他信息说明
- 点击"添加"

### 4. 编辑装备
- 在装备卡片上悬停，右侧会出现"编辑"按钮（蓝色铅笔图标）
- 点击编辑按钮打开编辑表单
- 修改需要更新的字段
- 点击"保存装备"提交更改

### 5. 导出/导入数据
- **导出**: 在项目菜单中点击"导出 JSON"或"导出 CSV"
  - JSON：保存完整项目数据（包含分类结构）
  - CSV：保存装备列表到电子表格
- **导入**: 在项目菜单中点击"导入数据"
  - 选择之前导出的 JSON 文件
  - 导入成功后会创建新项目

### 6. 查看统计
- 右侧"统计信息"面板实时显示：
  - 总重量
  - 总金额
  - 装备数量
  - 平均重量
- "分类重量占比"饼图展示各分类的重量分布

## 项目结构

```
src/
├── components/
│   ├── ProjectSelector.jsx       # 项目选择器
│   ├── ProjectForm.jsx           # 项目创建表单
│   ├── CategoryTree.jsx          # 分类树组件
│   ├── CategoryForm.jsx          # 分类创建表单
│   ├── EquipmentList.jsx         # 装备列表组件
│   ├── EquipmentForm.jsx         # 装备创建表单
│   └── WeightChart.jsx           # 重量统计和饼图
├── hooks/
│   └── useLocalStorage.js        # 本地存储 Hook
├── styles/
│   └── globals.css               # 全局样式和 Glassmorphism 效果
├── App.jsx                       # 主应用组件
└── index.js                      # 应用入口

public/
└── index.html                    # HTML 模板

webpack.config.js                 # Webpack 配置
tailwind.config.js               # Tailwind CSS 配置
postcss.config.js                # PostCSS 配置
```

## 技术栈

- **React** - UI 框架
- **Tailwind CSS** - 样式框架
- **Recharts** - 图表库（饼图）
- **Lucide React** - 图标库
- **Webpack** - 模块打包器
- **Babel** - JavaScript 编译器
- **LocalStorage** - 浏览器本地存储

## 设计风格

采用 **Glassmorphism（玻璃态）** 设计风格：
- 背景模糊效果
- 半透明卡片
- 现代化配色
- 平滑动画和过渡效果

## 数据存储

所有数据都保存在浏览器的 LocalStorage 中，包括：
- `projects` - 所有项目数据
- `selectedProjectId` - 当前选中的项目
- `expandedCategories` - 分类展开状态

清除浏览器数据后，所有信息将丢失。建议定期导出备份。

## 浏览器兼容性

支持所有现代浏览器：
- Chrome/Edge 90+
- Firefox 88+
- Safari 14+

## 许可证

MIT License

## 更新日志

### v1.0.0
- ✨ 首次发布
- 🎨 Glassmorphism UI 设计
- 📊 实时饼图统计
- 💾 LocalStorage 数据持久化
- 🌳 树形分类系统
