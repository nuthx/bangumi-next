set positional-arguments

default:
    @just --list

# 启动原生开发窗口，监听文件变化
dev:
    go tool mygo dev

# 生成 MyGo Fluent Icon 代码
icons:
    go tool iconify -input internal/fluent/icons.json -out internal/fluent/icons_gen.go

# 运行所有测试
test:
    go test ./...

# 执行静态检查和测试
check: test
    go vet ./...

# 打包当前平台，可追加 MyGo 构建参数
build *args:
    go tool mygo build "$@"
