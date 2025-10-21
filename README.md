# Zeus

## 快速指引

* Protobuf 代码生成请参考 [protoc-gen-zeus](./tools/protoc-gen-zeus/README.md)
* 脚手架工具使用请参考 [z-boot](./tools/z-boot/README.md)
* 外部依赖说明请参考 [pkg](./pkg/README.md)

## 基础说明

* 本库包含 Golang基础框架、基础依赖、脚手架生成工具等

* Golang 版本要求最低 1.21

* 使用该库需要设置如下环境变量

  ```shell
  go env -w GO111MODULE=on
     
  go env -w GOSUMDB=off
  ```

## 项目结构

|      目录       |        说明        |
|:-------------:|:----------------:|
|    .gitlab    |     issue 模板     |
|     docs      |        文档        |
|   internal    |       内部包        |
|      pkg      |     可使用外部依赖包     |
|     tools     |       工具包        |
| .golangci.yml | golangci-lint 规则 |

### internal 目录

|  目录  |   说明   |
|:----:|:------:|
| test | 内部测试依赖 |

### tools 目录

|       目录        |       说明        |
|:---------------:|:---------------:|
|     z-boot      |     脚手架生成工具     |
| protoc-gen-zeus | Protobuf 代码生成工具 |
