# 高校科研课题管理平台

## 项目简介

高校科研课题管理平台是一个面向高校科研管理部门的综合性信息管理系统，旨在帮助高校高效管理科研课题的全生命周期，涵盖项目立项、经费管控、实验记录、论文成果、专利申报及校企合作台账等核心业务场景。

## 适用场景

- 高校科研处/科技处对全校科研项目的统一管理
- 院系级科研秘书对本院项目的日常管理
- 课题组负责人对课题经费、实验、成果的管理
- 校企合作项目的跟踪与台账管理
- 科研成果（论文、专利）的归档与统计

## 核心功能

### 1. 项目立项
- 支持项目创建、编辑、删除、查询
- 项目状态管理：进行中、已结题、暂停、已取消
- 项目信息包括名称、描述、负责人、所属院系、起止日期、预算等
- 项目详情页集成关联的经费、实验、论文、专利、合作信息

### 2. 经费管控
- 经费收入与支出记录管理
- 按项目查看经费流水
- 经费分类管理：设备费、材料费、差旅费、劳务费、纵向经费、横向经费等
- 经费统计汇总：总收入、总支出、余额

### 3. 实验记录
- 实验创建、查看、删除
- 按项目关联实验
- 记录实验名称、描述、实验人员、实验日期、实验结果、实验状态

### 4. 论文成果
- 论文信息录入、查看、删除
- 按项目关联论文
- 记录论文标题、作者、期刊、发表日期、DOI、论文状态

### 5. 专利申报
- 专利信息录入、查看、删除
- 按项目关联专利
- 记录专利名称、类型（发明专利/实用新型/外观设计）、发明人、申请日期、申请号、专利状态

### 6. 校企合作台账
- 合作信息录入、查看、删除
- 按项目关联合作
- 记录企业名称、联系人、联系电话、合作类型、起止日期、合作描述、合作状态

### 7. 综合看板
- 项目总数统计
- 经费总额统计（收入/支出/余额）
- 论文、专利、实验、合作数量统计
- 项目状态分布可视化
- 各院系项目分布
- 近期项目动态

## 技术栈

| 技术 | 说明 |
|------|------|
| Go 1.22 | 后端开发语言 |
| Gin | Web框架 |
| SQLite | 嵌入式数据库 |
| HTML Templates | 服务端渲染模板 |
| bcrypt | 密码加密 |
| CSS3 | 前端样式 |

## 目录结构

```
research-project/
├── Dockerfile              # Docker构建文件
├── rule.md                 # 项目规范
├── prompts.csv             # 提示词配置
├── publish_private_github.sh  # GitHub发布脚本
├── .github.env.example     # GitHub环境变量示例
├── .gitignore
├── ssh_plugin/             # SSH插件
│   ├── entrypoint.sh
│   └── install_ssh.sh
└── repo/
    ├── go.mod
    ├── go.sum
    ├── .gitignore
    ├── README.md
    ├── patch/
    ├── src/
    │   ├── main.go         # 程序入口
    │   ├── seed.go         # 种子数据
    │   ├── config/         # 配置
    │   │   ├── app.go
    │   │   └── database.go
    │   ├── controllers/    # 控制器
    │   │   ├── auth.go
    │   │   ├── project.go
    │   │   ├── fund.go
    │   │   ├── experiment.go
    │   │   ├── paper.go
    │   │   ├── patent.go
    │   │   ├── cooperation.go
    │   │   └── dashboard.go
    │   ├── middleware/      # 中间件
    │   │   └── auth.go
    │   ├── models/         # 数据模型
    │   │   ├── user.go
    │   │   ├── project.go
    │   │   ├── fund.go
    │   │   ├── experiment.go
    │   │   ├── paper.go
    │   │   ├── patent.go
    │   │   └── cooperation.go
    │   ├── routes/         # 路由
    │   │   └── routes.go
    │   └── services/       # 业务逻辑
    │       ├── user_service.go
    │       ├── project_service.go
    │       ├── fund_service.go
    │       ├── experiment_service.go
    │       ├── paper_service.go
    │       ├── patent_service.go
    │       └── cooperation_service.go
    ├── templates/          # HTML模板
    │   ├── base.html
    │   ├── index.html
    │   ├── partials/
    │   ├── auth/
    │   ├── projects/
    │   ├── funds/
    │   ├── experiments/
    │   ├── papers/
    │   ├── patents/
    │   ├── cooperations/
    │   └── dashboard/
    └── static/             # 静态资源
        ├── css/style.css
        └── js/main.js
```

## Docker启动方式

```bash
# 构建镜像
docker build -t research-project .

# 运行容器
docker run -d -p 8080:8080 --name research-project research-project

# 启用SSH
docker run -d -p 8080:8080 -p 2222:22 -e ENABLE_SSH=true --name research-project research-project

# 访问应用
# 浏览器打开 http://localhost:8080
```

## 本地启动方式

### 前提条件
- Go 1.22+
- GCC（SQLite CGO依赖）

### 启动步骤

```bash
cd repo

# 安装依赖
go mod tidy

# 运行
go run ./src/

# 或编译后运行
go build -o server ./src/
./server
```

启动后访问 http://localhost:8080

## 默认账号

| 用户名 | 密码 | 角色 | 姓名 |
|--------|------|------|------|
| admin | admin123 | admin | 系统管理员 |
| zhangsan | 123456 | user | 张三 |
| lisi | 123456 | user | 李四 |

## 可扩展方向

1. **权限管理**：基于角色的细粒度权限控制（RBAC），支持院系级、项目级权限
2. **数据导入导出**：支持Excel/CSV格式的批量数据导入导出
3. **消息通知**：项目到期提醒、经费预警、审批通知等
4. **审批流程**：项目立项审批、经费报销审批等工作流引擎
5. **数据可视化**：更丰富的图表展示，如经费趋势图、成果产出统计图
6. **文件管理**：支持论文PDF、专利证书等文件上传与存储
7. **API接口**：提供RESTful API，支持移动端和第三方系统对接
8. **全文搜索**：基于项目名称、论文标题等关键词的全文检索
9. **审计日志**：记录用户操作日志，支持审计追溯
10. **多数据库支持**：支持MySQL、PostgreSQL等主流数据库
