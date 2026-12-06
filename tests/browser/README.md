# 手机浏览器回归

使用 Node.js 24，首次运行先安装依赖与浏览器：

    npm ci
    npx playwright install chromium webkit
    npm run test:mobile

命令会构建前端，再使用 Chromium、WebKit 检查 320、360、390、430、768、844、1024、1440 像素宽度，覆盖横屏、长文本、大金额、触控区域、中文输入、项目切换、收藏复用、导入导出与短屏弹窗。

测试服务器仅监听 127.0.0.1:4173，提供 dist 静态文件，不代理后端。每个用例使用独立浏览器数据，API 请求均被拦截。

报告在 playwright-report/index.html；页面、菜单和短屏弹窗截图在 test-results。失败时保留追踪记录，可用 npx playwright show-trace 打开对应 trace.zip。

这些检查使用浏览器引擎和尺寸模拟，包括模拟可视区域缩小、偏移；真实手机的系统键盘、刘海安全区、浏览器地址栏和文件下载行为仍需设备验收。
