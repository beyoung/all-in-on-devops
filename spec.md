# 可观测web项目demo

我需要做一个混合web架构的可观测的项目demo，使用到的技术方案是
## web框架
python fastapi
golang fiber

## 数据库 
kv redis
db postgresql

## 可观测
VictoriaMetrics 性能监控
VictoriaLogs 日志存储
VictoriaTraces trace链路排查
grafana ui 展示
vectorio 采集日志信息

## 部署 两套方案
1 
docker
docker compose 

2 k3s


项目可以在单机上运行起来。
单机的配置是 
mac book pro m1 16G
