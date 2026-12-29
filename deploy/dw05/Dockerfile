# DingWei 0.5 Hub 容器制件（DW05-CT-001）
#
# 🔴 镜像里只有 0.5 Hub 自己。不带 PostgreSQL、Redis、Kafka，也不带 shell、包管理器、
#    curl/wget。理由不是「小」，是**可核**：最终层只有一个静态二进制时，
#    「镜像里有没有外部组件」这件事能被一条扫描判出来（checks/check-image-contents.sh）；
#    只要留一个 shell，这条判据就退化成「我们没装过」的自述。
#
# 🔴 与 main 上那份 WorkPulse Dockerfile 的关系：形状同源（多阶段 + distroless/static），
#    但**不是同一份**，也不共用 build.sh。0.5 的构建闸在 deploy/dw05/build-hub.sh，
#    它只编 0.5 Hub 一个 cmd；根 build.sh 会编 workpulse/fcs/file-service/nodeagent 四件，
#    把那四件编进 0.5 镜像就违反「镜像里只有 0.5 Hub 自己」。
#
# 基础镜像按 digest 钉死：标签会漂（golang:1.22.2 与 distroless 的 nonroot 都会被重推），
# 标签漂了「同源码同产物」就不成立。digest 由 deploy/dw05/base-images.env 提供，
# build-image.sh 在 --release 下强制要求两个 digest 都已填。
ARG DW05_BUILDER_REF=golang:1.22.2
ARG DW05_RUNTIME_REF=gcr.io/distroless/static-debian12:nonroot

FROM ${DW05_BUILDER_REF} AS build
WORKDIR /src
# 先拷依赖清单再拷源码：源码变动不使依赖层失效。
COPY go.mod go.sum ./
COPY third_party ./third_party
ENV GOFLAGS=-mod=readonly
RUN go mod download
COPY . .
ARG SOURCE_COMMIT
ARG DW05_HUB_PKG=./cmd/dw05hub
ARG DW05_VERSION
# build-hub.sh 是 0.5 侧「来源注入 + 可复现 flags」的单一实现。
# 它自己会拒绝空的 SOURCE_COMMIT、非 40 位小写十六进制、以及不是 go1.22.2 的工具链。
# DW05_SKIP_TREE_CHECK=1：构建上下文由 `git archive <commit>` 导出，里面没有 .git，
# 「HEAD 一致」「工作树干净」这两项在层里判不了；它们已由宿主侧 build-image.sh
# 在导出之前判过，且导出内容恒等于该 commit，因此这里跳过的是**已判过的两项**。
RUN SOURCE_COMMIT="$SOURCE_COMMIT" DW05_HUB_PKG="$DW05_HUB_PKG" DW05_SKIP_TREE_CHECK=1 \
    deploy/dw05/build-hub.sh /out
# 自证：二进制自报的 commit 必须等于注入的 commit。对不上就不是这份源码编的。
RUN /out/dw05hub -version | grep -qF "$SOURCE_COMMIT"
# 容器内的挂载点。宿主 bind mount 会盖住这两个目录；先建出来是为了
# --read-only 根文件系统下挂载点一定存在，且属主就是运行期 uid。
RUN mkdir -p /mnt/data/db /mnt/data/state && chown -R 2005:2005 /mnt/data

FROM ${DW05_RUNTIME_REF}
ARG SOURCE_COMMIT
ARG DW05_VERSION
LABEL org.opencontainers.image.title="dingwei-dw05-hub" \
      org.opencontainers.image.revision="${SOURCE_COMMIT}" \
      org.opencontainers.image.version="${DW05_VERSION}" \
      org.opencontainers.image.source="https://github.com/zhangzongchu2019/dingwei" \
      com.dingwei.dw05.component="hub-only"
COPY --from=build /out/dw05hub /app/dw05hub
COPY --from=build --chown=2005:2005 /mnt/data /data
# 固定 uid:gid 2005 与宿主属主同号。distroless 里没有可用的 /etc/passwd 条目，
# 所以这里写数字不写名字；unit 的 docker run 也写 --user 2005:2005。
USER 2005:2005
# 🔴 容器内监听 0.0.0.0:8905 是**本方案要求的形状**，不是疏忽：
#    容器跑在自己的 network namespace 里，宿主侧由 --publish 127.0.0.1:8905:8905
#    只在回环上发布。若把容器内改成 127.0.0.1，docker 的端口转发就连不上它，
#    等于把服务关死。「不得有 0.0.0.0 监听」这条判据的作用域是**宿主 netns**，
#    判法见 checks/check-unit-contract.sh 与 checks/check-loopback-only.sh。
ENV DW05_HUB_ADDR=0.0.0.0:8905 \
    DW05_DB_PATH=/data/db/hub.db \
    DW05_STATE_DIR=/data/state
EXPOSE 8905
ENTRYPOINT ["/app/dw05hub"]
