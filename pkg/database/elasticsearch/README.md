# elasticsearch

## 基本用途

1. es数据库工具，底层使用 https://github.com/elastic/go-elasticsearch
2. 具体的配置见Config注释

## 日志渲染模版

使用方式见logrender包

默认渲染模版为 %J{tseUSX}

以下为当前包支持的格式化字符

* %T：结束时间
* %S：打印日志的调用源
* %s：开始时间
* %U：context中的uuid
* %t：日志标题
* %X：汇总的es参数
* %D：数据源名称
* %d：操作持续时间
* %M：请求方法
* %u：请求路径
* %R：请求参数
* %a：响应状态码
* %r：响应内容

## 示例

见example_test.go的example