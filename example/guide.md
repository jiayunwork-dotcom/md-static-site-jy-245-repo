# 使用指南

## 命令行参数

- `-src`：含 `.md` 的源目录（默认 `.`）
- `-out`：输出目录（默认 `public`）
- `-assets`：是否拷贝资源文件（默认开启）
- `-clean`：构建前清空输出目录

## 示例

```sh
go run . -src example -out public
```

构建完成后，`public/` 下即为生成的静态站点。
