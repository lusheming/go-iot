# 🌐 Go IoT Platform

> 高性能、可扩展的企业级物联网平台

一个基于Go语言开发的现代化IoT平台，采用六边形架构设计，支持百万级设备接入，提供完整的设备管理、数据处理和用户管理功能。

## ✨ 核心特性

### 🚀 高性能架构
- **六边形架构**：清晰的层次分离，易于测试和扩展
- **多协议支持**：HTTP/WebSocket/MQTT/CoAP/LwM2M
- **可插拔组件**：消息总线、存储引擎、规则引擎
- **异步处理**：非阻塞的消息处理管道

### 🔌 协议适配器
- **HTTP/REST API**：标准的RESTful接口
- **WebSocket**：实时双向通信
- **MQTT 3.1.1**：物联网标准协议
- **CoAP**：轻量级受约束设备协议
- **LwM2M v1.0**：设备管理协议

### 📊 数据处理
- **消息总线**：内存/Kafka/Pulsar可选
- **设备影子**：Redis存储的设备状态管理
- **规则引擎**：灵活的业务规则处理
- **时序存储**：ClickHouse历史数据存储

### 👥 企业级管理
- **现代化Web UI**：Vue 3 + Element Plus
- **RBAC权限控制**：基于角色的访问控制
- **多租户支持**：完整的租户数据隔离
- **审计日志**：操作追踪和合规支持
- **JWT认证**：安全的令牌认证机制

## 🏗️ 系统架构

```mermaid
graph TB
    subgraph "设备接入层"
        HTTP[HTTP/REST]
        WS[WebSocket]
        MQTT[MQTT]
        CoAP[CoAP]
        LwM2M[LwM2M]
    end
    
    subgraph "协议适配层"
        PA[Protocol Adapters]
    end
    
    subgraph "业务服务层"
        IS[数据接入服务]
        AS[管理后台服务]
        AUTH[认证服务]
    end
    
    subgraph "消息总线"
        MEM[内存总线]
        KAFKA[Kafka]
        PULSAR[Pulsar]
    end
    
    subgraph "存储层"
        REDIS[Redis影子]
        CH[ClickHouse时序]
        MEMORY[内存存储]
    end
    
    subgraph "管理界面"
        VUE[Vue 3 前端]
        API[Admin API]
    end
    
    HTTP --> PA
    WS --> PA
    MQTT --> PA
    CoAP --> PA
    LwM2M --> PA
    
    PA --> IS
    PA --> AS
    PA --> AUTH
    
    IS --> MEM
    IS --> KAFKA
    IS --> PULSAR
    
    IS --> REDIS
    IS --> CH
    AS --> MEMORY
    
    VUE --> API
    API --> AS
```

## 🚦 快速开始

### 环境要求

- **Go 1.21+**
- **Node.js 18+** (前端开发)
- **Redis** (可选，设备影子)
- **ClickHouse** (可选，时序数据)
- **Kafka/Pulsar** (可选，消息队列)

### 1. 克隆项目

```bash
git clone https://github.com/your-org/go-iot.git
cd go-iot
```

### 2. 安装依赖

```bash
# 后端依赖
go mod download

# 前端依赖
cd web
npm install
cd ..
```

### 3. 启动服务

#### 启动后端服务

```bash
# 设置认证令牌（可选）
export IOT_AUTH_TOKEN=your-secret-token

# 启动网关服务
go run ./cmd/iot-gateway
```

#### 启动前端开发服务

```bash
cd web
npm run dev
```

### 4. 访问系统

- **管理界面**: http://localhost:3000
  - 用户名: `admin`
  - 密码: `admin123`
- **API接口**: http://localhost:8080
- **健康检查**: http://localhost:8080/healthz

## 📖 配置说明

### 环境变量配置

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `IOT_ENV` | 运行环境 | `dev` |
| `IOT_HTTP_ADDR` | HTTP服务地址 | `:8080` |
| `IOT_MQTT_ADDR` | MQTT服务地址 | `:1883` |
| `IOT_COAP_ADDR` | CoAP服务地址 | `:5683` |
| `IOT_AUTH_TOKEN` | API认证令牌 | `""` |
| `IOT_BUS_TYPE` | 消息总线类型 | `memory` |
| `IOT_REDIS_ADDR` | Redis地址 | `""` |
| `IOT_CH_ADDR` | ClickHouse地址 | `""` |

### 消息总线配置

#### Kafka配置
```bash
export IOT_BUS_TYPE=kafka
export IOT_KAFKA_BROKERS=localhost:9092
export IOT_KAFKA_GROUP=iot-group
```

#### Pulsar配置
```bash
export IOT_BUS_TYPE=pulsar
export IOT_PULSAR_URL=pulsar://localhost:6650
export IOT_PULSAR_SUB=iot-sub
```

### 存储配置

#### Redis影子存储
```bash
export IOT_REDIS_ADDR=localhost:6379
```

#### ClickHouse时序存储
```bash
export IOT_CH_ADDR=localhost:9000
export IOT_CH_USER=default
export IOT_CH_PASS=password
export IOT_CH_DB=iot
```

## 🔌 API文档

### 设备数据接入

#### HTTP接入
```bash
POST /ingest
Authorization: Bearer your-token
Content-Type: application/json

{
  "deviceId": "sensor001",
  "payload": {
    "temperature": 25.5,
    "humidity": 60
  },
  "meta": {
    "tenant": "acme",
    "product": "sensor"
  }
}
```

#### WebSocket接入
```javascript
const ws = new WebSocket('ws://localhost:8080/ws?deviceId=sensor001&token=your-token');

ws.send(JSON.stringify({
  temperature: 25.5,
  humidity: 60
}));
```

#### MQTT接入
```bash
# 发布数据
mosquitto_pub -h localhost -p 1883 \
  -t "iot/device001/data" \
  -m '{"temperature": 25.5}'
```

### 管理API

#### 用户登录
```bash
POST /auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "admin123"
}
```

#### 设备管理
```bash
# 获取设备列表
GET /admin/devices?page=0&size=20
Authorization: Bearer jwt-token

# 创建设备
POST /admin/devices
Authorization: Bearer jwt-token
Content-Type: application/json

{
  "id": "device001",
  "name": "温湿度传感器",
  "productId": "sensor_th"
}
```

#### 设备影子
```bash
# 查询影子
GET /admin/shadow?deviceId=device001
Authorization: Bearer jwt-token

# 更新期望状态
PATCH /admin/shadow/desired
Authorization: Bearer jwt-token
Content-Type: application/json

{
  "deviceId": "device001",
  "desired": {
    "setpoint": 23.0
  }
}
```

#### 命令下发
```bash
POST /admin/command
Authorization: Bearer jwt-token
Content-Type: application/json

{
  "deviceId": "device001",
  "payload": {
    "action": "restart"
  }
}
```

## 👥 用户权限管理

### 角色类型

| 角色 | 描述 | 权限范围 |
|------|------|----------|
| `admin` | 系统管理员 | 全部权限 |
| `tenant` | 租户管理员 | 租户内设备和用户管理 |
| `operator` | 操作员 | 设备操作和监控 |
| `viewer` | 只读用户 | 查看权限 |

### 权限列表

- **设备权限**: `device:read`, `device:write`, `device:delete`
- **影子权限**: `shadow:read`, `shadow:write`
- **命令权限**: `command:send`
- **用户权限**: `user:read`, `user:write`, `user:delete`
- **租户权限**: `tenant:read`, `tenant:write`
- **审计权限**: `audit:read`

## 🔨 构建部署

### 本地构建

```bash
# 构建后端
go build -o bin/iot-gateway ./cmd/iot-gateway

# 构建前端
cd web
npm run build
```

### Docker构建

```bash
# 构建后端镜像
docker build -t go-iot:latest .

# 构建前端镜像
cd web
docker build -t go-iot-web:latest .
```

### 生产部署

#### 使用Kafka + Redis + ClickHouse

```bash
# 启动依赖服务
docker-compose up -d kafka redis clickhouse

# 配置环境变量
export IOT_ENV=prod
export IOT_BUS_TYPE=kafka
export IOT_KAFKA_BROKERS=kafka:9092
export IOT_REDIS_ADDR=redis:6379
export IOT_CH_ADDR=clickhouse:9000

# 启动服务
./bin/iot-gateway
```

#### Kubernetes部署

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: iot-gateway
spec:
  replicas: 3
  selector:
    matchLabels:
      app: iot-gateway
  template:
    spec:
      containers:
      - name: iot-gateway
        image: go-iot:latest
        env:
        - name: IOT_BUS_TYPE
          value: "kafka"
        - name: IOT_KAFKA_BROKERS
          value: "kafka:9092"
```

## 📊 监控指标

### 健康检查

```bash
curl http://localhost:8080/healthz
```

### 日志格式

```json
{
  "level": "info",
  "timestamp": "2025-08-09T19:42:32.908+0800",
  "logger": "iot-gateway",
  "message": "device data ingested",
  "deviceId": "sensor001",
  "topic": "iot.acme.sensor.data",
  "size": 45
}
```

### 性能指标

- **吞吐量**: > 10万消息/秒
- **延迟**: < 10ms (P99)
- **内存使用**: < 100MB (空载)
- **CPU使用**: < 10% (空载)

## 🔄 扩展指南

### 添加新协议适配器

1. 实现协议接口
2. 注册到主程序
3. 配置路由规则

```go
// 实现协议适配器
type CustomProtocolServer struct {
    // ...
}

func (s *CustomProtocolServer) Start() error {
    // 协议处理逻辑
    return nil
}

// 注册到主程序
customSrv := NewCustomProtocolServer(log, cfg, ing)
go customSrv.Start()
```

### 添加新存储适配器

1. 实现存储接口
2. 添加配置项
3. 注入依赖

```go
// 实现存储接口
type CustomStore struct {
    // ...
}

func (s *CustomStore) Get(ctx context.Context, key string) ([]byte, error) {
    // 存储逻辑
    return nil, nil
}

// 注入到服务
customStore := NewCustomStore(cfg.CustomStoreAddr)
service := ingress.NewService(log, bus, cfg, shadow, rules, customStore)
```

## 🧪 测试

### 运行测试

```bash
# 单元测试
go test ./...

# 集成测试
go test -tags=integration ./...

# 压力测试
go test -bench=. ./internal/...
```

### 测试覆盖率

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 🤝 贡献指南

1. Fork项目
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 打开Pull Request

### 代码规范

- 遵循Go官方代码规范
- 使用`golangci-lint`检查代码质量
- 为新功能添加单元测试
- 为公共API添加注释

## 📄 许可证

本项目采用 [MIT License](LICENSE) 许可证。

## 🙏 致谢

- [Go](https://golang.org/) - 强大的系统编程语言
- [Vue.js](https://vuejs.org/) - 渐进式JavaScript框架
- [Element Plus](https://element-plus.org/) - Vue组件库
- [Kafka](https://kafka.apache.org/) - 分布式流处理平台
- [Redis](https://redis.io/) - 内存数据库
- [ClickHouse](https://clickhouse.com/) - 列式数据库

## 📞 联系我们

- 📧 Email: support@go-iot.com
- 🐛 Issues: [GitHub Issues](https://github.com/your-org/go-iot/issues)
- 📖 Wiki: [项目Wiki](https://github.com/your-org/go-iot/wiki)
- 💬 讨论: [GitHub Discussions](https://github.com/your-org/go-iot/discussions)

---

⭐ 如果这个项目对您有帮助，请给我们一个星标！ 