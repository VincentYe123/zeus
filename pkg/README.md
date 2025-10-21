# 外部依赖包

## 目录结构

|    包名     |  说明   |
|:---------:|:-----:|
|   base    | 基础依赖  |
| database  | 数据库依赖 |
| goroutine | 协程封装  |
|    log    |  日志   |
|    mq     | MQ依赖  |
|    net    | 网络依赖  |
|   zeus    | 框架依赖  |

### base 目录

|     包名     |            说明             |
|:----------:|:-------------------------:|
|  context   |        自定义 context        |
|   ctime    |     自定义时间类型，常用于解析配置文件     |
|  decimal   |          小数处理工具           |
|  deepcopy  |         结构体间拷贝工具          |
|  encrypt   |          加密相关工具           |
| filewriter |       可分割的文件 writer       |
|    hook    | 组件统一注入工具，可注入日志、链路、数据统计等功能 |
| logrender  |          日志渲染工具           |
|    net     |          网络常用工具           |
|    null    |         空值及零值结构体          |
|  reflect   |          反射相关工具           |
|  runtime   |          运行时相关工具          |
|   slice    |         切片操作相关工具          |
|  strings   |          字符串相关工具          |
|     sw     |          滑动窗口算法           |

### database目录

|      包名       |         说明          |
|:-------------:|:-------------------:|
| elasticsearch | elasticsearch 数据库封装 |
|     hbase     |     hbase 数据库封装     |
|     mongo     |     mongo 数据库封装     |
|     redis     |     redis 数据库封装     |
|      sql      |     sql 数据库 ORM     |

### mq 目录

|  包名   |      说明       |
|:-----:|:-------------:|
| amqp  | RabbitMQ 消息队列 |
| kafka |  Kafka 消息队列   |

### net 目录

|       包名       |        说明        |
|:--------------:|:----------------:|
|     agollo     |    apollo 封装     |
| circuitbreaker |       断路器        |
|    errcode     |      异常错误码       |
|      gin       |      gin 封装      |
| gin/middleware |     gin 中间件      |
|  gin/request   | http request 请求  |
|  gin/response  | http response 响应 |
|   httpclient   |     http 客户端     |
|     metric     |       数据监控       |
|    redlock     |  基于 redis 的分布式锁  |
|     sentry     |   sentry 异常处理    |
|    tracing     |       链路跟踪       |
| trafficshaping |       流量控制       |

