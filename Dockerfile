# BUILD STAGE
FROM golang:1.26.0 as build

ARG APP_VERSION=dev
ARG GIT_COMMIT=unknown
ARG PIKO_CLI_VERSION=0.0.0-alpha.18
ENV DEBIAN_FRONTEND=noninteractive

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends curl ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && curl -fsSL "https://github.com/piko-sh/piko/releases/download/v${PIKO_CLI_VERSION}/piko-cli-${PIKO_CLI_VERSION}-linux-amd64.tar.gz" \
       | tar -xzf - -C /usr/local/bin piko \
    && chmod +x /usr/local/bin/piko

COPY go.mod go.sum ./
COPY ./politepages-piko /politepages-piko
RUN go mod edit -replace "github.com/politepixels/politepages-piko=../politepages-piko"
RUN go mod edit -replace "github.com/politepixels/politepages-piko/piko_provider=../politepages-piko/piko_provider"
RUN go mod download

COPY . .

RUN go mod edit -replace "github.com/politepixels/politepages-piko=../politepages-piko"
RUN go mod edit -replace "github.com/politepixels/politepages-piko/piko_provider=../politepages-piko/piko_provider"

RUN find /piko -type d -name "testdata" -print0 | xargs -0 rm -rf
RUN rm -rf /app/piko
RUN rm -rf /app/politepages-piko
RUN rm -rf /politepages-piko/.piko
RUN rm -rf /politepages-piko/.import

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOEXPERIMENT=greenteagc
RUN go build -o "bin/generator" cmd/generator/main.go
RUN mkdir -p dist && echo 'package dist' > dist/stub.go
RUN bin/generator all

RUN go build \
    -ldflags="-s -w -X 'main.Version=${APP_VERSION}' -X 'main.Commit=${GIT_COMMIT}'" \
    -o "bin/ndestates" \
    cmd/main/main.go


# RUNTIME STAGE
FROM golang:1.26.0 as runtime

WORKDIR /app

ENV PIKO_ENV="production"

COPY --from=build /app/bin/ndestates /app
COPY --from=build /app/.piko /app/.piko
COPY --from=build /app/dist/manifest.bin /app/dist/manifest.bin
COPY --from=build /usr/local/bin/piko /usr/local/bin/piko

CMD ["/app/ndestates", "prod"]
