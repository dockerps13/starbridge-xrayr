# XrayR

[![](https://img.shields.io/badge/TgChat-@XrayR讨论-blue.svg)](https://t.me/XrayR_project)
[![](https://img.shields.io/badge/Channel-@XrayR通知-blue.svg)](https://t.me/XrayR_channel)
![](https://img.shields.io/github/stars/dockerps13/starbridge-xrayr)
![](https://img.shields.io/github/forks/dockerps13/starbridge-xrayr)
![](https://github.com/dockerps13/starbridge-xrayr/actions/workflows/release.yml/badge.svg)
![](https://github.com/dockerps13/starbridge-xrayr/actions/workflows/docker.yml/badge.svg)
[![Github All Releases](https://img.shields.io/github/downloads/dockerps13/starbridge-xrayr/total.svg)]()


[English](https://github.com/dockerps13/starbridge-xrayr/blob/main/README-en.md)|[Iranian](https://github.com/dockerps13/starbridge-xrayr/blob/main/README_Fa.md)|[Vietnamese](https://github.com/dockerps13/starbridge-xrayr/blob/main/README-vi.md)

A Xray backend framework that can easily support many panels.

一个基于Xray的后端框架，支持V2ay,Trojan,Shadowsocks协议，极易扩展，支持多面板对接。

如果您喜欢本项目，可以右上角点个star+watch，持续关注本项目的进展。

使用教程：[详细使用教程](https://xrayr-project.github.io/XrayR-doc/)


## 免责声明

本项目只是本人个人学习开发并维护，本人不保证任何可用性，也不对使用本软件造成的任何后果负责。

## 特点

* 永久开源且免费。
* 支持V2ray，Trojan， Shadowsocks多种协议。
* 支持Vless和XTLS等新特性。
* 支持单实例对接多面板、多节点，无需重复启动。
* 支持限制在线IP
* 支持节点端口级别、用户级别限速。
* 配置简单明了。
* 修改配置自动重启实例。
* 方便编译和升级，可以快速更新核心版本， 支持Xray-core新特性。

## Reality 支持说明

当前版本已升级到 xray-core v1.8.20，并支持 VLESS + TCP + Reality + Vision 的自动节点生成路径。

已覆盖的能力包括：

* 支持 `NodeType: Vless`，以及 `NodeType: V2ray` 配合 `EnableVless: true`。
* 支持 `Security`/`TLSType` 为 `reality` 的节点配置。
* 支持本地 `REALITYConfigs`，也支持面板下发的 `REALITYConfig`。
* VLESS 用户默认使用 `xtls-rprx-vision`，也可以通过 `VlessFlow` 指定。
* 已对齐 V2RaySocks Reality 远程配置、newV2board VLESS、quic、httpupgrade、splitHTTP/xhttp 等上游能力。
* `RealityTrafficStats` 默认开启以保留用户流量统计；速度优先时可设为 `false`，跳过 Reality 用户 stats 热路径包装。

最小配置示例见 `main/config.yml.example` 中的 `Minimal VLESS + TCP + REALITY + Vision example`。

## 功能介绍

| 功能        | v2ray | trojan | shadowsocks |
|-----------|-------|--------|-------------|
| 获取节点信息    | √     | √      | √           |
| 获取用户信息    | √     | √      | √           |
| 用户流量统计    | √     | √      | √           |
| 服务器信息上报   | √     | √      | √           |
| 自动申请tls证书 | √     | √      | √           |
| 自动续签tls证书 | √     | √      | √           |
| 在线人数统计    | √     | √      | √           |
| 在线用户限制    | √     | √      | √           |
| 审计规则      | √     | √      | √           |
| 节点端口限速    | √     | √      | √           |
| 按照用户限速    | √     | √      | √           |
| 自定义DNS    | √     | √      | √           |

## 支持前端

| 前端                                                     | v2ray | trojan | shadowsocks             |
|--------------------------------------------------------|-------|--------|-------------------------|
| sspanel-uim                                            | √     | √      | √ (单端口多用户和V2ray-Plugin) |
| v2board                                                | √     | √      | √                       |
| [PMPanel](https://github.com/ByteInternetHK/PMPanel)   | √     | √      | √                       |
| [ProxyPanel](https://github.com/ProxyPanel/ProxyPanel) | √     | √      | √                       |
| [WHMCS (V2RaySocks)](https://v2raysocks.doxtex.com/)   | √     | √      | √                       |

## 软件安装

### 一键安装

```
bash <(curl -Ls https://raw.githubusercontent.com/dockerps13/starbridge-xrayr-script/master/install.sh)
```

### 使用Docker部署软件

[Docker部署教程](https://xrayr-project.github.io/XrayR-doc/xrayr-xia-zai-he-an-zhuang/install/docker)

### 手动安装

[手动安装教程](https://xrayr-project.github.io/XrayR-doc/xrayr-xia-zai-he-an-zhuang/install/manual)

## 配置文件及详细使用教程

[详细使用教程](https://xrayr-project.github.io/XrayR-doc/)

配置文件中的中文注释仅用于说明，不影响程序运行；实际运行只读取字段和值。

## Thanks

* [Project X](https://github.com/XTLS/)
* [V2Fly](https://github.com/v2fly)
* [VNet-V2ray](https://github.com/ProxyPanel/VNet-V2ray)
* [Air-Universe](https://github.com/crossfw/Air-Universe)

## Licence

[Mozilla Public License Version 2.0](https://github.com/dockerps13/starbridge-xrayr/blob/main/LICENSE)

## Telgram

[XrayR后端讨论](https://t.me/XrayR_project)

[XrayR通知](https://t.me/XrayR_channel)

## Stargazers over time

[![Stargazers over time](https://starchart.cc/dockerps13/starbridge-xrayr.svg)](https://starchart.cc/dockerps13/starbridge-xrayr)
