gen_example:
	go install github.com/favadi/protoc-go-inject-tag@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.33.0
	go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
	go install gitlab.qomolo.com/changqing.ye/zeus/tools/protoc-gen-zeus@latest
	protoc -I ./example/api \
	--go_out ./example/api --go_opt=paths=source_relative \
	--zeus_out ./example/api --zeus_opt=paths=source_relative \
	--openapi_out=fq_schema_naming=true,default_response=false:./example/api/app/v1 \
	example/api/app/v1/v1.proto
	protoc-go-inject-tag -input=./example/api/app/v1/*.pb.go