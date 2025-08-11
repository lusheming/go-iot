## 亿级设备接入 IoT 平台架构设计（可集群部署/动态扩容）

### 1. 目标与范围
- **目标**: 支撑≥1亿设备注册，≥3千万设备同时在线，摄取与分发稳定低延迟；支持多协议接入、水平扩展、跨地域多活、细粒度租户隔离与配额治理。
- **范围**: 设备接入、消息摄取与规则处理、设备影子/数字孪生、命令下发、时序/冷存储、运维观测、安全合规、弹性扩缩容、容灾多活、容量规划。
- **非目标（本期不覆盖）**: 端侧 SDK 实现细节、移动 App、业务上层场景编排。

### 2. 关键需求与指标
- **并发连接**: 3,000万+ 长连接（TCP/TLS/MQTT 等），连接数线性扩展。
- **消息吞吐**: 峰值 ≥ 3,000,000 msg/s（上行），下行指令 ≥ 300,000 cmd/s。
- **延迟**: P99 上行入库 < 3s；命令下发端到端 P99 < 2s（同地域）。
- **可靠性**: 年可用性 ≥ 99.95%；跨可用区容灾，跨地域 RPO ≤ 5分钟，RTO ≤ 15分钟（可选主动-主动）。
- **多租户**: 认证/鉴权隔离，配额/限流/计费维度按租户与产品线。
- **协议支持**: MQTT 3.1.1/5.0、HTTP/1.1、WebSocket、CoAP/LwM2M（经网关转接）。
- **安全合规**: 设备凭证生命周期、证书吊销、数据加密、审计留痕、GDPR/等保三级参考实践。

### 3. 总体架构
```mermaid
flowchart LR
    subgraph Edge[全球接入层/边缘]
      Anycast[Anycast DNS / GSLB]
      WAF[WAF / DDoS 防护]
      ELB[L4/L7 LB]
    end

    subgraph Ingress[协议接入与会话层]
      PGW[协议网关集群\n(MQTT/WS/HTTP/CoAP)]
      Sess[会话路由/粘性哈希\n(Shard by DeviceId)]
      Auth[设备认证/租户鉴权]
    end

    subgraph Pipe[消息管道]
      Kafka[Kafka/Pulsar 集群\n(热通道, 有序/可回溯)]
      Rules[规则/流处理\n(Flink/SQL/CEP)]
      DLQ[死信/重试]
    end

    subgraph State[设备状态与元数据]
      Twin[设备影子/数字孪生\n(缓存+持久化)]
      Meta[元数据与租户\n(TiDB/CockroachDB)]
      Cache[Redis Cluster]
    end

    subgraph Storage[存储层]
      TSDB[时序/OLAP: ClickHouse/Doris]
      Object[冷数据: S3/OBS/HDFS]
      Search[检索: OpenSearch]
    end

    subgraph Control[控制与下行]
      CmdBus[命令总线 Kafka/RedisStream]
      Delivery[投递编排/ACK/QoS]
    end

    subgraph API[平台与开放接口]
      AdminAPI[管理 API / RBAC]
      OpenAPI[开放 API / Webhook]
      Apigw[API Gateway / 限流/鉴权/审计]
    end

    Anycast --> WAF --> ELB --> PGW --> Sess --> Auth
    PGW -->|上行| Kafka --> Rules --> TSDB
    Rules --> Object
    Rules --> Search
    Sess --> Twin
    AdminAPI --> Meta
    OpenAPI --> Apigw --> CmdBus --> Delivery --> PGW
    Twin <--> Cache
    Meta <--> Twin
    Kafka --> DLQ
```

### 4. 组件设计
- **接入层（Anycast/GSLB + WAF + ELB）**
  - 就近接入与全局流量调度；DDoS 清洗；四层直通降低延迟，七层路由做协议感知。
- **协议网关集群（PGW）**
  - 终止 TLS/解析 MQTT/HTTP/WS/CoAP，会话维持与心跳保活。
  - 设备认证：PSK/Token/X.509 双向 TLS，支持租户/产品线隔离与配额。
  - 会话分片：按 `hash(deviceId)` 一致性哈希到 PGW 分片，支持会话迁移与平衡。
  - 上行写入 Kafka/Pulsar，分区键为 `deviceId` 保障设备内有序；QoS1/2 实现与重试。
- **消息管道（Kafka/Pulsar + 规则/流处理）**
  - 热通道：按租户/业务域分 Topic；保留 3-7 天可回溯；启用压缩与批量。
  - 流处理：Flink SQL/CEP 实时规则、聚合、告警；支持 Webhook/Serverless 动作。
  - DLQ/重试：幂等键（`messageId`）与指数退避，异常隔离。
- **设备影子/数字孪生（Twin）**
  - 热数据缓存（Redis）+ 持久化（TiDB/CockroachDB），支持部分字段补丁与版本冲突合并。
  - 变更事件写入 Kafka 提供订阅；与规则引擎联动。
- **命令总线与投递**
  - 下行指令写入 `CmdBus`（Kafka/RedisStream），以 `deviceId` 为 Key，确保路由到在线会话所在 PGW；支持过期、撤回、必达与 ACK。
- **存储层**
  - 时序/OLAP（ClickHouse/Doris）：冷热分层，分区按时间+租户，TTL 管理；物化视图/聚合表。
  - 冷存储（S3 兼容）：原始包、审计、离线分析；生命周期策略压缩/归档。
  - 检索（OpenSearch）：异常日志、告警检索与仪表盘。
- **平台与开放接口**
  - API Gateway（APISIX/Kong）：鉴权、限流、流量染色、审计；灰度与金丝雀。
  - 管理 API：租户/产品/设备/证书/规则/配额；RBAC、SAML/OIDC。
- **运维观测**
  - 指标：Prometheus/OpenTelemetry；日志：Loki；链路：Tempo/Jaeger；SLO 与告警。
  - 压测与混沌工程：连接仿真、消息模型、故障注入、限流与退避。

### 5. 数据流与命令流

#### 5.1 上行遥测时序
```mermaid
sequenceDiagram
  participant Dev as Device
  participant ELB as ELB/LB
  participant PGW as 协议网关
  participant K as Kafka/Pulsar
  participant F as Flink/Rules
  participant CH as ClickHouse/Doris

  Dev->>ELB: TLS/MQTT CONNECT
  ELB->>PGW: 转发
  PGW->>PGW: 认证/会话分片
  Dev-->>PGW: PUBLISH (QoS1)
  PGW->>K: 写入(Partition by deviceId)
  K-->>F: 消费与处理
  F->>CH: 写入时序/OLAP
  PGW-->>Dev: PUBACK
```

#### 5.2 下行命令投递
```mermaid
sequenceDiagram
  participant Ctrl as 控制台/API
  participant GW as API Gateway
  participant Bus as CmdBus
  participant PGW as 协议网关
  participant Dev as Device

  Ctrl->>GW: 下发命令(tenantId, deviceId)
  GW->>Bus: 生产消息(key=deviceId)
  Bus-->>PGW: 路由到持会话分片
  PGW->>Dev: 下发命令(QoS1/2)
  Dev-->>PGW: ACK/Result
  PGW->>GW: 回执/状态
```

### 6. 伸缩与多活容灾
- **水平扩展**: 全组件可横向扩展（PGW、Kafka Broker、Flink TaskManager、Redis 分片、CH/Doris 节点）。
- **弹性策略**:
  - 接入（PGW）：基于连接数/CPU/事件循环延迟的 HPA；KEDA 基于 Kafka Lag/自定义指标。
  - 规则/流处理：基于吞吐与背压自动扩缩；保存点+滚动升级。
  - 存储：分片扩容与 Rebalance；冷热分层。
- **多活**:
  - 同地域：跨可用区，StatefulSet 分区放置，分布式一致性（TiDB/CockroachDB）。
  - 跨地域：GSLB 引流就近接入；元数据多主（CRDT/冲突解决策略或单主多从）；Kafka Mirror/Topic 级复制（RPO 可配置）。
  - 业务读写就近，分析与管控异步跨域；降级策略（只接入、不下发或只读影子）。

### 7. 安全与治理
- 设备身份：PSK/Token/X.509；证书吊销列表（CRL/OCSP）；设备密钥轮换。
- 传输安全：TLS1.2+，IoT 场景首选 ECDHE + AESGCM；弱网 KeepAlive/心跳自适应。
- 多租户隔离：命名空间/Topic/配额隔离；边车限流与租户维度负载保护。
- 数据安全：静态/传输加密；细粒度加密域（PII 独立密钥）；审计与访问日志。
- 合规：数据驻留策略、数据最小化、可删除权；运营报表与追踪。

### 8. 数据模型（核心）
- **Device**: deviceId, tenantId, productId, status, credentialsRef, tags
- **DeviceSession**: deviceId, nodeId, connectedAt, lastSeen, qos, ip, proto
- **DeviceTwin**: deviceId, reported, desired, version, updatedAt
- **Message**: messageId, deviceId, tenantId, ts, topic, payload, qos, meta
- **Command**: commandId, deviceId, timeout, mustAck, ttl, status, result
- **Quota**: tenantId, maxConnections, throughputRps, storageTTL, topicACL

### 9. 容量规划（示例基线与公式）
- 设定：
  - 注册设备数 N = 1e8；同时在线率 α = 0.3 → 并发连接 ≈ 3e7。
  - 上行平均速率 β = 1 msg/min/设备（活跃设备按 3e7 计）→ 平均吞吐 ≈ 5e5 msg/s；峰值系数 γ = 3 → 峰值 ≈ 1.5e6 msg/s。
- 接入层（PGW）
  - 单节点连接能力 cConn = 300k（高性能机型，epoll/IO_uring，TLS 终止硬件加速可上探）。
  - 需要节点数 ≈ 3e7 / 3e5 = 100 节（预留 30% 裕量 → 130 节）。
  - 单节点上行吞吐 cRps = 20k-50k msg/s → 峰值 1.5e6 需 30-75 节满足吞吐；连接约束更强，取 130 节。
- Kafka/Pulsar
  - 峰值 1.5e6 msg/s，平均消息大小 512B，压缩后 0.3-0.5 倍。
  - Broker 数量：按磁盘/网络与分区数综合评估，建议 30-60 Broker，分区数 3k-10k（按租户/业务域拆分）。
  - 副本因子 RF=3；跨 AZ 放置；启用批量、零拷贝、PageCache 调优。
- 流处理/规则
  - 以 1 TaskManager ≈ 50k-100k msg/s 计，峰值需 15-30 TM；按规则复杂度倍增。
- 时序/OLAP
  - ClickHouse 计算与存储分离（S3 上冷分层），热节点 12-24 台起步；按每日 TB 级数据增长线性扩展。
- Redis Cluster
  - 影子与会话热点：起步 6-12 分片；业务维度水平扩容。

公式参考：
- 连接节点数 ≈ 并发连接 / 单节点连接能力 × 裕量
- 吞吐节点数 ≈ 峰值吞吐 / 单节点吞吐 × 裕量
- Kafka 分区数 ≈ 峰值消费并行度需求 × 安全系数（1.5-2）

### 10. 弹性与稳态策略
- 背压链路：PGW → Kafka（队列水位）→ Flink（背压指标）→ 下游存储限速；逐级降级与 shed。
- 限流与配额：租户/产品/设备维度限流；拒绝或降级路径（缓存影子只读）。
- 重试与幂等：消息 `messageId` + 去重缓存；命令超时/撤回；DLQ 分析与回放。
- 慢消费者保护：指令并发阈值、过载丢弃可回放消息、优先级队列。

### 11. 部署与交付
- 容器编排：Kubernetes（PGW StatefulSet/DaemonSet，Kafka Operator，Flink Operator，ClickHouse Operator）。
- 自动扩缩：HPA/KEDA（基于连接数、CPU、延迟、Kafka Lag）。
- 蓝绿/灰度：API Gateway 金丝雀；PGW 分片级滚更；Flink 保存点与有序回滚。
- 配置中心：Multi-Cluster GitOps（ArgoCD/Fleet）；密钥管理（KMS/SealedSecrets）。

### 12. 可运维性（Observability）
- 指标：
  - 连接：在线数、掉线率、握手失败、心跳 RTT。
  - 吞吐：入站/出站 RPS、Kafka Lag、Flink 背压、批量大小。
  - 存储：写入延迟、Part 大小、Compaction、查询 P95/99。
- 日志与追踪：统一 CorrelationId（tenantId-deviceId-messageId），端到端链路可观测。
- 仪表盘：按租户/产品线与区域维度切片；容量水位与成本可视化。

### 13. 备份与容灾策略
- 元数据（TiDB/CockroachDB）：增量备份+日志截断；跨域异步复制。
- Kafka：Mirror 级别复制/远端存储（Tiered Storage）。
- 时序/冷存储：对象存储多副本/跨区域复制；定期演练恢复时间。

### 14. 安全测试与合规
- 模糊测试与协议兼容性回归；证书吊销场景演练。
- PII/敏感数据分类与脱敏；访问审计报表；数据最小化策略。

### 15. 技术选型（参考）
- 接入：自研高性能网关（Go/Rust，epoll/IO_uring）或 EMQX/KubeEdge。
- 管道：Kafka（大生态）或 Pulsar（Topic 隔离与存储分离）。
- 流处理：Flink（SQL/CEP），轻量场景可用 Spark Structured Streaming 或自研算子。
- 影子：Redis Cluster + TiDB/CockroachDB。
- 时序/OLAP：ClickHouse 或 Apache Doris；检索 OpenSearch。
- API 网关：APISIX/Kong + OPA（细粒度策略）。

### 16. 里程碑与验收
- M1：百万设备压测通过（功能与稳态）
- M2：千万设备压测通过（弹性与降级）
- M3：跨地域多活与数据治理
- 验收：SLO 达标、容量水位健康、成本/性能比对齐预期

---

附：分区/路由命名建议
- Topic：`iot.${tenant}.${product}.${datatype}`（datatype: telemetry|event|log|cmd）
- Key：`deviceId`
- 资源标签：`region`, `az`, `tenant`, `product`, `env` 