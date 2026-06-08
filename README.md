# Smart Parking Management System

## English | [中文](#中文)

A smart parking lot management system built with Go, Gin, PostgreSQL, and Redis.

### Features
- Parking lot and zone management
- Real-time parking space monitoring
- License plate recognition (LPR) integration
- Automated entry/exit control
- Dynamic pricing and fee calculation
- Monthly/seasonal pass management
- Payment integration (WeChat Pay, Alipay)
- Reservation system
- Parking guidance (available spots display)
- Violation detection and management
- Revenue analytics and reporting
- IoT device management (barriers, sensors)

### Tech Stack
- Go 1.22 + Gin
- PostgreSQL 16 + Redis 7
- Docker Compose

### Quick Start
```bash
docker-compose up -d
go run cmd/api/main.go
```

### API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/v1/auth/login | Login |
| GET | /api/v1/parking-lots | List parking lots |
| GET | /api/v1/spaces/available | Available spaces |
| POST | /api/v1/entries | Vehicle entry |
| POST | /api/v1/exits | Vehicle exit |
| POST | /api/v1/payments | Process payment |
| GET | /api/v1/reservations | List reservations |
| GET | /api/v1/dashboard | Dashboard overview |

---

<a id="中文"></a>
# 智慧停车管理系统

基于 Go + Gin + PostgreSQL + Redis 构建的智慧停车场管理系统。

### 功能特性
- 停车场和区域管理
- 实时车位监控
- 车牌识别（LPR）集成
- 自动出入场控制
- 动态计费
- 月卡/季卡管理
- 微信/支付宝支付集成
- 车位预约系统
- 停车引导（空位显示）
- 违停检测和管理
- 收入分析和报表
- IoT设备管理（道闸、传感器）

### 技术栈
- Go 1.22 + Gin + PostgreSQL 16 + Redis 7

### 快速开始
```bash
docker-compose up -d
go run cmd/api/main.go
```
