# 脚手架工具

## 基础说明

* 该脚手架主要用于快速生成框架代码

## 安装

1. 设置环境变量

   ```shell
   go env -w GO111MODULE=on
      
   go env -w GOSUMDB=off
   ```

2. 安装

   ```shell
   #  Go 1.15 and below
   go get -u gitlab.qomolo.com/changqing.ye/zeus/tools/z-boot
   
   #  Go 1.16 and above
   go install gitlab.qomolo.com/changqing.ye/zeus/tools/z-boot@latest
   ```

## 生成 `Web` 类型应用

1. 生成名为`app`的`web`应用
   ```shell
   z-boot new --dir ./ --type web app
   ```

2. 进入`app`文件夹

3. 设置环境变量

   ```shell
   go env -w GO111MODULE=on
      
   go env -w GOSUMDB=off
   ```

4. 安装必要依赖

   ```shell
   make init
   make all
   ```

5. 设置环境变量`export ENV=local`

6. 运行`go run cmd/http/http.go`命令

7. 访问以下接口，验证是否成功

   ```shell
   # http://localhost:80
   curl --location --request GET 'http://localhost?user=zeus'
   ```

## 生成 `Kafka` 类型应用

1. 生成名为`app`的`kafka`应用
   ```shell
   z-boot new --dir ./ --type kafka app
   ```

2. 进入`app`文件夹

3. 设置环境变量

   ```shell
   go env -w GO111MODULE=on
      
   go env -w GOSUMDB=off
   ```

4. 安装必要依赖

   ```shell
   make init
   make all
   ```

5. 设置环境变量`export ENV=local`

6. 修改配置文件 `config.local.yaml`里`kafka`相关配置项

7. 运行`go run cmd/kafka/kafka.go`命令

## 生成 `Job` 类型应用

1. 生成名为`app`的`job`应用
   ```shell
   z-boot new --dir ./ --type job app
   ```

2. 进入`app`文件夹

3. 设置环境变量

   ```shell
   go env -w GO111MODULE=on
      
   go env -w GOSUMDB=off
   ```

4. 安装必要依赖

   ```shell
   make init
   make all
   ```

5. 设置环境变量`export ENV=local`

6. 运行`go run cmd/job/job.go`命令

## 已有应用生成不同类型服务

1. 给`app`应用生成不同类型的服务

2. 进入`app`文件夹

3. 给`app`应用生成`web2`服务
    ```shell
   z-boot new-server --dir ./ --type web app web2
   ```

4. 给`app`应用生成`job2`服务
   ```shell
   z-boot new-server --dir ./ --type job app job2
   ```

5. 给`app`应用生成`kafka2`服务
    ```shell
   z-boot new-server --dir ./ --type kafka app kafka2
   ```
