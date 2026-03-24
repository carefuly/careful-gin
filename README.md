# CarefulGin 1.0

一个基于 Gin 深度封装的企业级 Web 框架，主打**依赖注入 (DI)** 风格的模块化开发、版本化 API 路由管理、标准化分层架构，兼顾高性能与可维护性，降低企业级 Web 应用的开发与维护成本。

## 🎯 项目介绍
CarefulGin 1.0 基于 Gin 框架重构核心开发范式，核心设计围绕「依赖注入 + 分层解耦 + 约定优于配置」展开，首个版本已落地以下核心能力：
- 标准化的「DAO → Repository → Service → Handler」分层开发模式
- 容器化依赖注入，统一管理 DB/Redis/Config/Gin 等核心依赖
- 版本化 API 路由注册（如 /api/v1/xxx），支持模块化扩展
- 规范的 Web 资源目录（模板/静态资源），符合 Go 项目最佳实践
- 预留配置扩展能力（yaml 目录），适配后续功能迭代

### 核心特性
- ✅ 依赖注入容器化：统一管理核心依赖，避免零散传递，适配企业级开发
- ✅ 版本化 API 路由：按「版本+业务模块」拆分路由，易扩展、易维护
- ✅ 标准化分层架构：DAO/Repo/Service/Handler 职责清晰，降低耦合
- ✅ 规范的目录结构：遵循 Go 官方项目布局，提升团队协作效率
- ✅ 灵活的配置管理：基础配置（config/yaml）+ 扩展配置（yaml）分层设计
- ✅ 原生兼容 Gin 生态：可直接复用 Gin 中间件、模板引擎等生态能力

## 🚀 快速开始

### 环境准备
- Go 版本 ≥ 1.18（推荐 1.20+）
- 依赖管理：Go Mod
- 可选：MySQL/Redis（根据业务场景适配）

### 安装框架
```bash
# 克隆项目（示例）
git clone https://github.com/your-username/carefulgin.git
cd carefulgin

# 初始化依赖
go mod tidy