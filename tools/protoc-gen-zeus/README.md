# protoc-gen-zeus

从 protobuf 文件中生成使用 zeus 的 http 服务
## 安装

请确保安装了以下依赖:

- [go 1.16](https://golang.org/dl/)
- [protoc](https://github.com/protocolbuffers/protobuf)
- [protoc-gen-go](https://github.com/protocolbuffers/protobuf-go)
- [protoc-go-inject-tag](http://github.com/favadi/protoc-go-inject-tag)

注意由于使用 embed 特性，Go 版本必须大于 1.16

```bash
go install gitlab.qomolo.com/changqing.ye/zeus/tools/protoc-gen-zeus@latest
```

### protobuf 文件约定

默认情况下 rpc method 命名为 方法+资源，使用驼峰方式命名，生成代码时会进行映射

方法映射方式如下所示:

- `"GET", "FIND", "QUERY", "LIST", "SEARCH"`  --> GET
- `"POST", "CREATE"`  --> POST
- `"PUT", "UPDATE"`  --> PUT
- `"DELETE"`  --> DELETE

```protobuf
service BlogService {
  // 生成 http 路由为 post: /article
  rpc CreateArticle(Article) returns (Article) {}
}
```

除此之外还可以使用 google.api.http option 指定路由，可以通过添加 additional_bindings 使一个 rpc 方法对应多个路由

```protobuf
service BlogService {
  rpc GetArticles(GetArticlesReq) returns (GetArticlesResp) {
    // 可以通过添加 additional_bindings 使一个 rpc 方法对应多个路由
    option (google.api.http) = {
      get: "/v1/articles"
      additional_bindings {
        get: "/v1/author/{author_id}/articles"
      }
    };
  }
}
```

使用 inject_tag 重写结构体 tag，自动生成的代码会根据 content-type 不同选择使用不同的 tag 绑定参数，然后尝试绑定路径参数需设置 uri tag，然后尝试绑定 header 参数需设置 header tag
```protobuf
message GetArticlesReq {
  // @inject_tag: json:"title" binding:"required"
  string title = 1;

  // @inject_tag: json:"-" uri:"page
  int32 page = 2;

  // @inject_tag: json:"-" uri:"page_size"
  int32 page_size = 3;

  // @inject_tag: json:"-" header:"author_id"
  int32 author_id = 4;
}
```

### 文件生成

```bash
  protoc -I ./example/api \
  --go_out ./example/api --go_opt=paths=source_relative \
  --zeus_out ./example/api --zeus_opt=paths=source_relative \
  example/api/app/v1/v1.proto
  protoc-go-inject-tag -input=./example/api/app/v1/*.pb.go
```
