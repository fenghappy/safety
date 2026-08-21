![gophish logo](https://raw.github.com/gophish/gophish/master/static/images/gophish_purple.png)

Gophish
=======

![Build Status](https://github.com/gophish/gophish/workflows/CI/badge.svg) [![GoDoc](https://godoc.org/github.com/gophish/gophish?status.svg)](https://godoc.org/github.com/gophish/gophish)

基于 Gophish 的中文化网络钓鱼演练工具

本项目基于 [Gophish](https://getgophish.com) 二次修改，主要面向中文使用场景，增加了界面中文化、Webhook 提示增强、飞书机器人适配，以及模板二维码变量支持等能力，方便在企业内部开展安全演练与培训。

### 安装

安装方式很简单：下载并解压适用于你系统的 [Gophish 发布包](https://github.com/gophish/gophish/releases/)，然后直接运行对应二进制即可。Gophish 官方提供 Windows、macOS、Linux 平台的预编译版本。

### 从源码构建

**如果你要从源码构建，请确保 Go 版本不低于 1.10。**

```bash
git clone https://github.com/gophish/gophish.git
cd gophish
go build
```

构建完成后，当前目录下会生成 `gophish` 可执行文件。

### Docker

如果你更习惯容器方式，也可以直接使用官方 Docker 镜像：
[https://hub.docker.com/r/gophish/gophish/](https://hub.docker.com/r/gophish/gophish/)

### 初始使用

启动 Gophish 后，在浏览器中打开管理后台地址，然后使用日志里输出的默认管理员账号密码登录。

示例：

```text
time="2020-07-29T01:24:08Z" level=info msg="Please login with the username admin and the password 4304d5255378177d"
```

`v0.10.1` 之前的旧版本默认账号密码是：

- 用户名：`admin`
- 密码：`gophish`

### 文档

官方文档地址：
[http://getgophish.com/documentation](http://getgophish.com/documentation)

### 当前改动说明

本仓库在保留 Gophish 原始能力的基础上，重点增加了以下适配：

- 管理界面中文化
- 登录模板相关中文提示优化
- Webhook 测试结果增强显示
- 飞书机器人消息推送格式适配
- 模板变量中增加钓鱼链接二维码能力

### 问题反馈

如果你发现问题、缺少文档，或者希望继续补充中文化与本地化能力，可以基于本仓库继续修改。

### License
```
Gophish - Open-Source Phishing Framework

The MIT License (MIT)

Copyright (c) 2013 - 2020 Jordan Wright

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software ("Gophish Community Edition") and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
```
