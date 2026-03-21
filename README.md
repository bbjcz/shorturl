# 分布式短链接生成

### 功能

1. 注册短链接

2. 访问短链接时跳转到对应长链接

3. 支持设置统一的过期时间

### 部署方法

如果是Windows系统，需要使用交叉编译。

在Powershell中输入：

```PowerShell
$env:GOOS="linux"
$env:GOARCH="amd64"
```

然后运行：

```shell
go build -o app main.go
```

使用docker compose一键启动服务：

```shell
docker compose up -d
```

多个工作进程的分布式版本一键启动：

```shell
docker compose -f docker-compose-distributed.yml up -d
```

### 使用方法

#### 注册短链接

使用POST请求，URL为 `localhost:8888/add`

请求体类型为json，内容如下：

```json
{
    "url": "https://example.com/" //要注册的链接
}
```

响应结果如下：

```json
{
    "id": "mlVAhgQjHCA",
    "message": "ok"
}
```

代表短链接为 `localhost:8888/mlVAhgQjHCA`

#### 使用短链接

直接将短链接输入浏览器地址栏，则会跳转到先前注册的长连接。

### 原理

采用统一数据库 + 分布式后端程序的模式。

后端代码使用Golang + GIN，数据库为 MySQL + Redis, 并使用Nginx为多个工作进程进行分流。

在注册短链接时，使用雪花算法，保证多个工作进程生成出的每个id是唯一的。

注册短链接时，将通过雪花算法生成的id和长链接存储在MySQL中。

查询时，先在Redis中查询，若结果存在，直接返回结果；若结果不存在，再在MySQL中查询；若查到，则保存到Redis中，并返回结果；若未查到，说明链接不存在或已失效，在Redis中保存空值，以防止缓存穿透。

### 压测结果

#### 硬件环境（消费级电脑中等偏下水平）

CPU： R5 5600

内存：16G DDR4 2667MHz

固态硬盘：读取3500MB/s，写入3100MB/s

#### 测试条件

本地测试，单机单后端进程，查询测试程序中注册的短链接，新增:查询 = 1:10

#### 结果

QPS大约18000，结果出错率小于0.001%