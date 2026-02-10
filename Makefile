.PHONY: init proto grpc model deleteDemo help

# === 設定區 ===
serve ?=
endPoint ?=
protoPath ?=
name ?=
remote = ssh://git@swissknife.vip:2224/pd/cms/go-zero-template.git

# 自動轉換：PascalCase → snake_case
# 例如：DemoTest → demo_test
serve_snake := $(shell echo $(serve) | sed 's/\([A-Z]\)/_\1/g' | tr 'A-Z' 'a-z' | sed 's/^_//')

# 將變數 $(serve) 的值轉成全部小寫
# 例如：MyService -> myservice
serve_lower := $$(printf "%s" "$(serve)" | awk '{print tolower($$0)}')

# 將變數 $(serve) 的值轉成小駝峰形式
# 具體做法：將第一個字母轉成小寫，其餘保持原樣
# 例如：MyService -> myService
serve_camel := $$(printf "%s" "$(serve)" | awk '{printf tolower(substr($$0,1,1)) substr($$0,2)}')

# proto 相關設定
proto_root := proto/$(serve_snake)_$(endPoint)
proto_name := $(serve_snake)_$(endPoint).proto
# 生成 Service 名稱，第一個字母大寫
old_service_name := $$(printf "%s" "$(serve_snake)_$(endPoint)" | awk '{printf toupper(substr($$0,1,1)) substr($$0,2)}')

# 取得 go module
module := $(shell go list -m)

# === 指令區 ===
# 檢查參數共用邏輯
define CHECK_PARAMS
	@if [ -z "$(serve)" ]; then \
		echo "❌ 請加上 serve 參數，例如：make $(1) serve=Demo endPoint=mem"; \
		exit 1; \
	fi
	@if ! echo "$(serve)" | grep -Eq '^[A-Z][A-Za-z0-9]*$$'; then \
		echo "❌ 參數 serve 必須是大駝峰格式（例如：DemoTest）"; \
		exit 1; \
	fi
	@if [ -z "$(endPoint)" ]; then \
		echo "❌ 請加上 endPoint 參數 (mem(客端)、ctl(控端)、ag(管端)、common(全端共用)、internal(內部)、ctlag(控管端))"; \
		exit 1; \
	fi
	@if [ "$(endPoint)" != "mem" ] && [ "$(endPoint)" != "ctlag" ] && [ "$(endPoint)" != "ctl" ] && [ "$(endPoint)" != "ag" ] && [ "$(endPoint)" != "common" ] && [ "$(endPoint)" != "internal" ]; then \
		echo "❌ endPoint 參數錯誤，請輸入 mem、ctl、ag、common、internal、ctlag"; \
		exit 1; \
	fi
endef

define CHECK_PROTO
	@if [ -z "$(protoPath)" ]; then \
		echo "❌ 請加上 protoPath 參數，例如：make $(1) protoPath=proto/demo/demo_ctlag.proto"; \
		exit 1; \
	fi; \
	if [ ! -f "$(protoPath)" ]; then \
		echo "❌ $(protoPath) 不存在，請檢查檔案"; \
		exit 1; \
	fi
endef

# === 函式區 ===
# 將輸入字串轉成小駝峰
# Usage: $(call TO_CAMEL,string)
TO_CAMEL = $(shell echo $(1) | awk '{printf tolower(substr($$0,1,1)) substr($$0,2)}')

init:
	@if [ -z "$(name)" ]; then \
		echo "\033[1;33m❌ 請加上 name 參數，例如：make init name=grpc\033[0m"; \
		exit 1; \
	fi; \
	old_module=$$(grep '^module ' go.mod | awk '{print $$2}'); \
	if [ -z "$old_module" ]; then \
		echo "❌ 找不到 go.mod 裡的 module"; \
		exit 1; \
	fi; \
	echo "\033[1;36m🔹 將 module: $$old_module 替換成 $(name)\033[0m"; \
	find . -type f \( -name "*.go" -o -name "go.mod" -o -name "go.sum" \) | while read file; do \
		sed -i "" "s#$$old_module#$(name)#g" "$$file"; \
	done; \
	gofmt -s -w .; \
	echo "\033[1;32m✅ 替換完成\033[0m";

proto:
	$(call CHECK_PARAMS,proto); \
	goctl rpc -o $(proto_name) --remote $(remote); \
	if [ ! -d "$(proto_root)" ]; then \
		mkdir -p "$(proto_root)"; \
	fi; \
	if [ ! -f $(proto_root)/$(proto_name) ]; then \
		mv "$(proto_name)" "$(proto_root)/$(proto_name)"; \
	else \
		echo "\033[1;31m❌ $(proto_root)/$(proto_name) 存在，請手動檢查\033[0m"; \
		exit 1; \
	fi; \
	sed -i "" "s#/pb/$(serve_snake)_$(endPoint)#/pb/$(serve_lower)/$(endPoint)#g" "$(proto_root)/$(proto_name)"; \
	sed -i "" "s#$(old_service_name)#$(serve)#g" "$(proto_root)/$(proto_name)"; \
	echo "\033[1;32m✅ $(proto_root)/$(proto_name) 生成完成\033[0m"; \

grpc:
	$(call CHECK_PROTO,grpc); \
	goctl rpc protoc $(protoPath) --go_out=. --go-grpc_out=. --zrpc_out=. -c=false -m --style goZero --remote $(remote); \
	proto_file=$$(basename "$(protoPath)" .proto); \
	proto_camel=$$(echo "$$(basename "$(protoPath)" .proto)" | awk -F'_' '{printf tolower($$1); for(i=2;i<=NF;i++) printf toupper(substr($$i,1,1)) substr($$i,2)}'); \
	serve=$$(echo "$$proto_file" | sed -E 's/_[^_]+$$//'); \
	endPoint=$$(echo "$$proto_file" | sed -E 's/.*_//'); \
	serve_camel=$$(echo "$$serve" | awk -F'_' '{printf tolower(substr($$1,1,1)) substr($$1,2); for(i=2;i<=NF;i++){printf toupper(substr($$i,1,1)) substr($$i,2)}}'); \
	serve_lower=$$(echo "$$serve" | tr -d '_' | tr '[:upper:]' '[:lower:]'); \
	serve_pascal=$$(echo "$$serve" | awk -F'_' '{for(i=1;i<=NF;i++){printf toupper(substr($$i,1,1)) substr($$i,2)}}'); \
	endPoint_pascal=$$(echo "$$endPoint" | awk '{printf toupper(substr($$0,1,1)) substr($$0,2)}'); \
	etc_file="etc/$$endPoint$$serve_pascal.yaml"; \
	echo "\033[1;36m================= ⚙️ 開始調整 etc =================\033[0m"; \
	if [ ! -f "$$etc_file" ]; then \
		if [ -f "etc/$$serve_camel$$endPoint_pascal.yaml" ]; then \
			mv "etc/$$serve_camel$$endPoint_pascal.yaml" "$$etc_file"; \
		fi; \
	else \
		rm -f "etc/$$serve_camel$$endPoint_pascal.yaml"; \
	fi; \
	echo "\033[1;32m✅ etc 調整完成\033[0m"; \
	cmd_root=cmd/$$serve_lower/$$endPoint; \
	if [ ! -d "$$cmd_root" ]; then \
		mkdir -p "$$cmd_root"; \
	fi; \
	can_edit_main=false; \
	echo "\033[1;36m================= 🧩 開始調整 cmd =================\033[0m"; \
	if [ ! -f "$$cmd_root/main.go" ]; then \
		if [ -f "$$serve_camel$$endPoint_pascal.go" ]; then \
			can_edit_main=true; \
			mv "$$serve_camel$$endPoint_pascal.go" "$$cmd_root/main.go"; \
			sed -i "" "s#$$serve_camel$$endPoint_pascal#$$serve_camel#g" "$$cmd_root/main.go"; \
			sed -i "" "s#config.Config#config.$${serve_pascal}Config#g" "$$cmd_root/main.go"; \
			if grep -q "defer s.Stop()" "$$cmd_root/main.go"; then \
				if ! grep -q "notice.SetProjectName" "$$cmd_root/main.go"; then \
					perl -i -pe "s/^(\s*)defer s\.Stop\(\)/\n\t\/\/ 設定通知用的專案名稱\n\tnotice.SetProjectName(\"$(module) - $$serve_lower\")\n\n\tdefer s.Stop()/" "$$cmd_root/main.go"; \
				fi; \
				if ! grep -q "MetadataCheckInterceptor" "$$cmd_root/main.go"; then \
					perl -i -pe "s/^(\s*)defer s\.Stop\(\)/\n\t\/\/ 攔截器\n\ts.AddUnaryInterceptors(\n\t\t\/\/ 檢查 Metadata & 阻擋非法請求\n\t\tinterceptor.MetadataCheckInterceptor(),\n\t\t\/\/ 檢查 Source & 阻擋來源錯誤請求\n\t\tinterceptor.SourceCheckInterceptor(cmdx.GetSource()),\n\t\t\/\/ log 初始化\n\t\tinterceptor.LoggingInterceptor(),\n\t\t\/\/ 回傳 API資料\n\t\tinterceptor.ReturnInterceptor(),\n\t)\n\n\tdefer s.Stop()/" "$$cmd_root/main.go"; \
				fi; \
			fi; \
			goimports -w "$$cmd_root/main.go"; \
			config_file=internal/config/config.go; \
			if ! grep -q "type $$serve_pascal"Config" struct" "$$config_file"; then \
				echo "" >> $$config_file; \
				echo "// $${serve_pascal}Config 定義 $$serve_pascal RPC 服務的設定結構" >> $$config_file; \
				echo "type $$serve_pascal"Config" struct {" >> $$config_file; \
				echo "    // go-zero 的 RPC 伺服器設定" >> $$config_file; \
				echo "    zrpc.RpcServerConf" >> $$config_file; \
				echo "}" >> $$config_file; \
			fi;\
		fi; \
		echo "\033[1;32m✅ cmd 調整完成\033[0m"; \
	else \
		echo "\033[1;31m❌ $$cmd_root/main.go 已存在請手動處理\033[0m"; \
		echo "\033[1;33m如有新增或移除 proto service，請將對應的 Register 搬移\033[0m"; \
		echo "\033[1;33m皆都要刪除 $${proto_camel}.go\033[0m"; \
	fi; \
	echo "\033[1;36m================= 🚀 開始調整 svc =================\033[0m"; \
	old_svc_file="internal/svc/serviceContext.go"; \
	new_svc_file="internal/svc/$${serve_camel}ServiceContext.go"; \
	if [ ! -f "$$new_svc_file" ]; then \
		if [ -f "$$old_svc_file" ]; then \
			sed -i "" "s#config.Config#config.$${serve_pascal}Config#g" "$$old_svc_file"; \
			sed -i "" "s#ServiceContext#$${serve_pascal}ServiceContext#g" "$$old_svc_file"; \
			mv "$$old_svc_file" "$$new_svc_file"; \
		fi; \
	else \
		rm -f $$old_svc_file; \
	fi; \
	echo "\033[1;32m✅ svc 調整完成\033[0m"; \
	echo "\033[1;36m================= 🛠️ 開始調整 logic、server =================\033[0m"; \
	services=$$(grep -E '^service[[:space:]]+[A-Za-z0-9_]+' $(protoPath) | awk '{print $$2}' | tr -d '{'); \
	logic_root="internal/logic"; \
	server_root="internal/server"; \
	for s in $$services; do \
		s_lower=$$(echo "$$s" | tr '[:upper:]' '[:lower:]'); \
		s_camel=$$(echo "$$s" | awk '{printf tolower(substr($$0,1,1)) substr($$0,2)}'); \
		if [ "$$can_edit_main" = true ]; then \
			sed -i "" "s#server/$$s_lower#server/$$s_lower/$$endPoint#g" "$$cmd_root/main.go"; \
			sed -i "" "s#NewServiceContext#New$${serve_pascal}ServiceContext#g" "$$cmd_root/main.go"; \
		fi; \
		logic_service_path="$$logic_root/$$s_lower"; \
		if [ ! -d "$${logic_service_path}/$$endPoint" ]; then \
			mkdir -p "$${logic_service_path}/$$endPoint"; \
		fi; \
		server_service_path="$$server_root/$$s_lower"; \
		if [ ! -d "$${server_service_path}/$$endPoint" ]; then \
			mkdir -p "$${server_service_path}/$$endPoint"; \
		fi; \
		old_server_file="$$server_service_path/$$s_camel"Server.go; \
		new_server_file="$$server_service_path/$$endPoint/$$s_camel"Server.go; \
		if [ -f "$$old_server_file" ]; then \
			sed -i "" "s#logic/$$s_lower#logic/$$s_lower/$$endPoint#g" "$$old_server_file"; \
			sed -i "" "s#$${s_lower}logic#$$endPoint$${s_lower}logic#g" "$$old_server_file"; \
			sed -i "" "s#ServiceContext#$${serve_pascal}ServiceContext#g" "$$old_server_file"; \
			mv "$$old_server_file" "$$new_server_file"; \
		fi; \
		awk -v svc="$$s" '\
			BEGIN {in_service=0} \
			/^[[:space:]]*service[[:space:]]+/ { \
				if ($$2 == svc) in_service=1; else in_service=0; next; \
			} \
			in_service && /^[[:space:]]*rpc[[:space:]]+/ { \
				gsub(/^[[:space:]]*rpc[[:space:]]+/, "", $$0); \
				split($$0, arr, /[ (]/); \
				rpc=arr[1]; \
				rpc_lower=tolower(substr(rpc,1,1)) substr(rpc,2); \
				print rpc_lower; \
			} \
			in_service && /^[[:space:]]*}/ {in_service=0} \
		' $(protoPath) | while read rpc_name; do \
			old_rpc_file="$$logic_service_path/$$rpc_name"Logic.go; \
			new_rpc_file="$$logic_service_path/$$endPoint/$$rpc_name"Logic.go; \
			if [ -f "$$old_rpc_file" ]; then \
				if [ ! -f "$$new_rpc_file" ]; then \
					sed -i "" "s#$${s_lower}logic#$$endPoint$${s_lower}logic#g" "$$old_rpc_file"; \
					sed -i "" "s#ServiceContext#$${serve_pascal}ServiceContext#g" "$$old_rpc_file"; \
					mv "$$old_rpc_file" "$$new_rpc_file"; \
				else \
					rm -f "$$old_rpc_file"; \
				fi; \
			fi; \
		done; \
	done; \
	echo "\033[1;32m✅ logic、server 調整完成\033[0m"; \
	echo "\033[1;36m================= 🛠️ 開始調整 interface =================\033[0m"; \
	application_interface_root="internal/interface/application";\
	if [ ! -d "$$application_interface_root" ]; then \
		mkdir -p "$$application_interface_root"; \
	fi; \
	application_interface_file="$${application_interface_root}/$${serve_camel}Interface.go";\
	if [ ! -f "$$application_interface_file" ]; then \
		touch "$$application_interface_file"; \
		echo 'package application' > "$$application_interface_file"; \
		echo '' >> "$$application_interface_file"; \
		echo "// $${serve_pascal}Service 介面宣告" >> "$$application_interface_file"; \
		echo "type $${serve_pascal}Service interface {" >> "$$application_interface_file"; \
		echo "}" >> "$$application_interface_file"; \
	fi; \
	repository_interface_root="internal/interface/repository";\
	if [ ! -d "$$repository_interface_root" ]; then \
		mkdir -p "$$repository_interface_root"; \
	fi; \
	repository_interface_file="$${repository_interface_root}/$${serve_camel}Interface.go";\
	if [ ! -f "$$repository_interface_file" ]; then \
		touch "$$repository_interface_file"; \
		echo 'package repository' > "$$repository_interface_file"; \
		echo '' >> "$$repository_interface_file"; \
		echo "// $${serve_pascal}Repository 介面宣告" >> "$$repository_interface_file"; \
		echo "type $${serve_pascal}Repository interface {" >> "$$repository_interface_file"; \
		echo "}" >> "$$repository_interface_file"; \
	fi; \
	echo "\033[1;32m✅ interface 調整完成\033[0m"; \
	echo "\033[1;36m================= 🛠️ 開始調整 application =================\033[0m"; \
	application_root="internal/application"; \
	if [ ! -d "$$application_root" ]; then \
		mkdir -p "$$application_root"; \
	fi; \
	application_file="$${application_root}/$${serve_camel}Service.go"; \
	if [ ! -f "$$application_file" ]; then \
		touch "$$application_file"; \
		echo 'package application' > "$$application_file"; \
		echo '' >> "$$application_file"; \
		echo "import \"$(module)/internal/interface/application\"" >> "$$application_file"; \
		echo '' >> "$$application_file"; \
		echo "type (" >> "$$application_file"; \
		echo "    $${serve_camel}ServiceImpl struct {" >> "$$application_file"; \
		echo "    }" >> "$$application_file"; \
		echo ")" >> "$$application_file"; \
		echo '' >> "$$application_file"; \
		echo "var _ application.$${serve_pascal}Service = (*$${serve_camel}ServiceImpl)(nil)" >> "$$application_file"; \
		echo '' >> "$$application_file"; \
		echo "// New$${serve_pascal}Service 建立並回傳一個新的 $${serve_pascal}Service 實例" >> "$$application_file"; \
		echo "func New$${serve_pascal}Service() application.$${serve_pascal}Service {" >> "$$application_file"; \
		echo "    return &$${serve_camel}ServiceImpl{}" >> "$$application_file"; \
		echo "}" >> "$$application_file"; \
	fi; \
	echo "\033[1;32m✅ application 調整完成\033[0m"; \
	echo "\033[1;36m================= 🛠️ 開始調整 repository =================\033[0m"; \
	repository_root="internal/repository"; \
	if [ ! -d "$$repository_root" ]; then \
		mkdir -p "$$repository_root"; \
	fi; \
	repository_file="$${repository_root}/$${serve_camel}Repository.go"; \
	if [ ! -f "$$repository_file" ]; then \
		touch "$$repository_file"; \
		echo 'package repository' > "$$repository_file"; \
		echo '' >> "$$repository_file"; \
		echo "import \"$(module)/internal/interface/repository\"" >> "$$repository_file"; \
		echo '' >> "$$repository_file"; \
		echo "type (" >> "$$repository_file"; \
		echo "    $${serve_camel}RepositoryImpl struct {" >> "$$repository_file"; \
		echo "    }" >> "$$repository_file"; \
		echo ")" >> "$$repository_file"; \
		echo '' >> "$$repository_file"; \
		echo "var _ repository.$${serve_pascal}Repository = (*$${serve_camel}RepositoryImpl)(nil)" >> "$$repository_file"; \
		echo '' >> "$$repository_file"; \
		echo "// New$${serve_pascal}Repository 建立並回傳一個新的 $${serve_pascal}Repository 實例" >> "$$repository_file"; \
		echo "func New$${serve_pascal}Repository() repository.$${serve_pascal}Repository {" >> "$$repository_file"; \
		echo "    return &$${serve_camel}RepositoryImpl{}" >> "$$repository_file"; \
		echo "}" >> "$$repository_file"; \
	fi; \
	echo "\033[1;32m✅ repository 調整完成\033[0m"; \
	echo "\033[1;36m================= 🛠️ 開始調整 domain =================\033[0m"; \
	domain_root="internal/domain"; \
	if [ ! -d "$$domain_root" ]; then \
		mkdir -p "$$domain_root"; \
	fi; \
	domain_serve_root="$${domain_root}/$$serve_lower"; \
	if [ ! -d "$$domain_serve_root" ]; then \
		mkdir -p "$$domain_serve_root"; \
	fi; \
	domain_serve_file="$${domain_serve_root}/struct.go"; \
	if [ ! -f "$$domain_serve_file" ]; then \
		touch "$$domain_serve_file"; \
		echo "package $$serve_lower" > "$$domain_serve_file"; \
		echo '' >> "$$domain_serve_file"; \
		echo "// 存放服務結構用的" >> "$$domain_serve_file"; \
	fi; \
	echo "\033[1;32m✅ domain 調整完成\033[0m"; \
	gofmt -s -w .; \
	go mod tidy; \
	go mod vendor; \

model:
	@if [ -z "$(database)" ]; then \
		echo "❌ 請加上 database 參數，例如：make model database={database} table={table}"; \
		exit 1; \
	fi; \
	if [ -z "$(table)" ]; then \
		echo "❌ 請加上 table 參數，例如：make model database={database} table={table}"; \
		exit 1; \
	fi; \
	goctl model mysql datasource --url="root:root@tcp(127.0.0.1:3306)/$(database)" --table="$(table)" --style goZero --dir="internal/model" --remote $(remote); \
	table_camel=$(call TO_CAMEL,$(table)); \
	echo "\033[1;32m✅ model建置完成\033[0m"; \
	echo "\033[1;34m新增檔案：\033[0m"; \
	echo "internal/model/$${table_camel}Model_gen.go"; \
	echo "internal/model/$${table_camel}Model.go"; \

deleteDemo:
	@rm -rf cmd/demo; \
	rm -f etc/local/demo.yaml; \
	rm -f internal/application/demoService.go; \
	rm -f internal/config/config.go; \
	rm -rf internal/logic/demoservice; \
	rm -f internal/model/agCommRoundModel_gen.go; \
	rm -f internal/model/agCommRoundModel.go; \
	rm -f internal/repository/demoRepository.go; \
	rm -rf internal/server/demoservice; \
	rm -f internal/svc/demoServiceContext.go; \
	rm -rf pb/demo; \
	rm -rf proto/demo_ctl; \
	rm -f internal/external/durian.go; \
	rm -f internal/interface/application/demoInterface.go; \
	rm -f internal/interface/repository/demoInterface.go; \
	rm -rf internal/domain/demo; \

help:
	@echo ""
	@echo "\033[1;36m📘 gRPC 服務生成 Makefile 使用說明\033[0m"
	@echo ""
	@echo "\033[1;36m基本指令：\033[0m"
	@echo "  \033[1;33mmake init name=<新 module 名稱>\033[0m"
	@echo "      將 go.mod 及專案內所有檔案的 module 替換成指定名稱"
	@echo ""
	@echo "  \033[1;33mmake proto serve=<服務名稱> endPoint=<環境>\033[0m"
	@echo "      根據 proto 生成 proto 檔與服務目錄結構"
	@echo ""
	@echo "  \033[1;33mmake grpc protoPath=<proto檔案路徑>\033[0m"
	@echo "      根據 proto 生成 Go gRPC 代碼"
	@echo ""
	@echo "  \033[1;33mmake model database=<資料庫名稱> table=<資料表名稱>\033[0m"
	@echo "      生成對應的 model 代碼"
	@echo ""
	@echo "  \033[1;33mmake deleteDemo\033[0m"
	@echo "      刪除 demo 服務相關的所有生成檔案與目錄"
	@echo ""
	@echo "\033[1;36m🔧 參數說明：\033[0m"
	@echo "  \033[1;33mname\033[0m         新 module 名稱，用於 init 指令替換整個專案 module"
	@echo "  \033[1;33mserve\033[0m        要產生的 Serve 名稱（大駝峰格式）"
	@echo "  \033[1;33mendPoint\033[0m     環境類型：mem(客端)、ctl(控端)、ag(管端)、common(全端共用)、internal(內部)、ctlag(控管端)"
	@echo "  \033[1;33mprotoPath\033[0m    指定 proto 檔路徑，例如 proto/demo/demo_ctlag.proto"
	@echo "  \033[1;33mdatabase\033[0m     資料庫名稱，用於 model 建置"
	@echo "  \033[1;33mtable\033[0m        資料表名稱，用於 model 建置"
	@echo ""
	@echo "\033[1;36m📌 使用範例：\033[0m"
	@echo "  \033[1;33mmake init name=newName\033[0m"
	@echo "  \033[1;33mmake proto serve=Demo endPoint=mem\033[0m"
	@echo "  \033[1;33mmake grpc protoPath=proto/demo/demo_mem.proto\033[0m"
	@echo "  \033[1;33mmake model database=mydb table=demo_table\033[0m"
	@echo "  \033[1;33mmake deleteDemo\033[0m"
	@echo ""
