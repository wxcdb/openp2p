# OpenP2P Android 客户端

开源、轻量的 P2P 组网与 SD-WAN 工具。项目保留 OpenP2P Go 核心能力，并重做了 Android 客户端界面、连接流程与后台运行体验。

**当前版本：3.25.23** · [下载 APK](https://github.com/wxcdb/openp2p/releases/tag/v3.25.23) · [查看全部 Release](https://github.com/wxcdb/openp2p/releases)

> APK 仅通过 GitHub Releases 发布，源码仓库不保存二进制文件。

## 界面预览

| 连接（已连接） | SD-WAN 节点 | 连接（未连接） |
| :---: | :---: | :---: |
| <img src="doc/images/android-ui/connect_connected.png" width="260"> | <img src="doc/images/android-ui/nodes_connected.png" width="260"> | <img src="doc/images/android-ui/connect_idle.png" width="260"> |
| 状态、网络信息与断开入口集中在首屏 | 网络参数与节点列表分区展示 | 启动后保持未连接，需手动发起连接 |

| 深色主题 + 超大字体 | 后台保活 | 运行日志 |
| :---: | :---: | :---: |
| <img src="doc/images/android-ui/settings_dark_xlarge.png" width="260"> | <img src="doc/images/android-ui/background_keepalive.png" width="260"> | <img src="doc/images/android-ui/log_page.png" width="260"> |
| 主题与字体大小即时生效 | 按手机厂商提供保活设置指引 | 查看核心服务日志并刷新 |

## UI 改版与主要变动

### 1. 三 Tab 信息架构

- 由单页堆叠改为底部导航：**连接 / 节点 / 设置**。
- 连接操作、SD-WAN 网络与节点状态、外观和通用设置分组展示，减少首屏干扰。
- 统一卡片式布局、状态圆点与颜色语义（已连接 / 连接中 / 未连接 / 连接失败）。

### 2. 连接页

- 首屏展示当前状态、本机节点、SD-WAN 网络、网关地址、在线节点数。
- Token 输入增加纯数字校验，仅保存在本机；支持一键打开控制台获取 Token。
- 启动 App 不自动连接；连接中防止重复操作，断开前弹出二次确认。
- 连接状态与实际 VPN / 前台服务生命周期同步：服务被系统回收或 VPN 已断开时，不再残留“已连接”假状态。
- 修复断开连接时的闪退问题，并完善异常状态下的重连流程。

### 3. SD-WAN 节点页

- 展示当前状态、SD-WAN 网络、组网模式（全互联 / 中心节点）、中心节点、网关地址、隧道数与 MTU。
- 节点列表标注 **本机 / 直连 / 中转** 标签，展示虚拟 IP、在线状态、延迟、中转节点及可访问网段。
- 未加入 SD-WAN 网络时显示空状态提示。

### 4. 设置与个性化

- 主题支持 **跟随系统 / 浅色 / 深色**，状态栏与导航栏同步适配。
- 字体大小支持 **小 / 标准 / 大 / 超大** 四档，全局即时生效，不依赖重启页面。
- 设置项集中为：控制台与 Token、后台保活设置、运行日志、关于 OpenP2P。

### 5. 辅助页面

- **后台保活**：提供电池优化、应用详情入口，并整理华为 / 荣耀、小米 / Redmi、OPPO / 一加 / 真我、vivo / iQOO、三星、魅族的后台运行设置说明。
- **运行日志**：支持刷新、查看日志尾部，便于排查连接问题。
- **关于弹窗**：展示客户端版本与项目地址。

### 6. 构建与安装包

- Release 默认仅打包 `arm64-v8a`，开启代码混淆与资源压缩，并压缩内置 native 库，APK 约 4 MB。
- 最低支持 Android 8.0（API 26），目标 SDK 34。

## 功能特性

- **P2P 直连**：支持 UDP / TCP 打洞、UPnP、IPv6，直连失败时可通过共享节点中转。
- **SD-WAN 组网**：通过 Android 系统 VPN 接口接入虚拟网络，访问同一网络内的其他节点与网段。
- **加密通信**：节点间使用 TLS 1.3 + AES 加密，中转节点无法获取通信明文。
- **轻量跨平台核心**：Go 核心可运行于 Windows、Linux、macOS 等平台，Android 客户端通过 `openp2p.aar` 复用核心能力。
- **开源**：MIT License。

## 下载与安装

1. 打开 [Releases · v3.25.23](https://github.com/wxcdb/openp2p/releases/tag/v3.25.23)。
2. 下载 `OpenP2P-3.25.23-arm64-release.apk`。
3. 在 Android 手机（arm64）上安装并授予 VPN 权限。
4. 在 [console.openp2p.cn/profile](https://console.openp2p.cn/profile) 获取 Token，粘贴到连接页后点击“连接”。

当前发布包信息：

| 项目 | 值 |
| --- | --- |
| 包名 | `cn.openp2p` |
| 版本 | `3.25.23`（versionCode `32523`） |
| 系统要求 | Android 8.0+ |
| 架构 | `arm64-v8a` |
| 文件大小 | 4,125,559 字节 |

## 从源码构建

### Android 客户端

依赖：JDK 17、Android SDK 34、Gradle Wrapper（仓库已包含）。核心库 `app/app/libs/openp2p.aar` 已随源码提交。

```bash
cd app
./gradlew assembleRelease
```

Release 签名读取本地 `app/keystore.properties`（未提交到仓库）。如需在模拟器上调试，可临时加入 x86_64：

```bash
./gradlew assembleDebug -Pabi=arm64-v8a,x86_64
```

### Go 核心

Go 1.20（兼容 Win7）：

```bash
make
```

手动编译 Linux amd64 示例：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o openp2p -ldflags '-s -w' -gcflags '-l' -p 8 -installsuffix cgo ./cmd
```

## 项目结构

```text
├─ app/                       Android 客户端（Kotlin + ViewBinding）
│  └─ app/src/main/java/cn/openp2p/
│     ├─ OpenP2PService.kt    VPN 与前台服务
│     └─ ui/                  连接、节点、设置、保活、日志页面
├─ core/                      Go 核心与 gomobile 绑定
├─ cmd/                       命令行入口
├─ doc/images/android-ui/     README 使用的 Android 界面截图
├─ release/                   本地构建产物目录（已忽略，发布走 Releases）
└─ docker/                    服务端/测试相关文件
```

## 安全说明

- 节点间通信使用 TLS 1.3 与 AES 双重加密，中转节点只负责转发数据，无法读取明文。
- Token 仅保存在本机，不会写入源码仓库。
- 请勿将签名文件、`keystore.properties`、个人 Token 或包含真实凭据的截图提交到仓库。

## 免责声明

本项目基于开源 OpenP2P 供学习与合法使用，禁止用于非法用途。因不当使用本项目造成的损失，项目及贡献者不承担责任。

## License

[MIT License](LICENSE)