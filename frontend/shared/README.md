# 课程标签预览

页面调用 `@yimoka/shared` 已有的 `strToOptions`，将逗号分隔的课程标签实时转换为下拉选项。此演练从 npm 安装 `@yimoka/shared@0.1.1`，依赖版本和完整性由 package-lock.json 记录。独立运行只需 Node 24 和 npm。

```sh
cd frontend/shared
npm ci
npm run build
npm run preview -- --host 127.0.0.1 --port 4173
```

打开 http://127.0.0.1:4173，输入 `语法,口语`，下拉框应显示这两个选项。清空输入后下拉框禁用。升级时执行 `npm install --save-exact @yimoka/shared@版本`，并提交更新后的 lockfile。
