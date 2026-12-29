<p align="center">
    <img src="images/logo.png" width=55%/ alt="">
    <br>
    <div align="center">
        <img src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-F09199" alt="Platform">
        <img src="https://img.shields.io/github/downloads/nuthx/bangumi-next/total?color=F09199" alt="Downloads">
        <img src="https://img.shields.io/github/license/nuthx/bangumi-next?color=F09199" alt="License">
    </div>
</p>

# BangumiNext

用 Go 和 MyGo Native UI 构建的番剧文件夹批量重命名工具。支持自动识别、关联动画更正和自定义命名模板。

<p align="center">
    <img src="images/screenshot.png" alt="BangumiNext">
</p>

## 使用

#### 自动修改

<p align="center">
    <img src="images/01.gif" width="88%" alt="Auto rename">
</p>

1. 拖入动画文件夹，或点击「选择文件夹」批量添加。
2. 点击「开始分析」。应用会将提取的番名发给 AniList，用日文名查询 Bangumi，再通过 Bangumi Link 查找关联动画。
3. 选中一行查看命名结果。识别有误时，可以右键选择关联动画更正，也可以右键删除不需要的文件夹。
4. 点击「重命名」核对完整路径。确认后才会移动文件夹，批量操作中途失败时，已完成的移动不会自动撤销。

#### 手动修改

<p align="center">
    <img src="images/02.gif" width="88%" alt="Manual rename">
</p>

1. 拖入动画文件夹，并选中需要识别的动画。
2. 在详情区输入框中填入对应的 Bangumi ID，点击「更正」即可手动识别。
3. 确认重命名结果无误后，点击「重命名」完成操作。

## 识别流程

```mermaid
flowchart TD
    A["拖入 / 选择动画文件夹"] --> B["AniTitle 识别动画名并标记语言 (latin / chinese / japanese)"]
    B --> C["填入表格「动画名」列 (支持右键手动修改名称与语言)"]
    C --> D["点击「开始分析」"]
    D --> E{"语言类型"}

    E -- "latin" --> F["请求 AniList 搜索，获取候选列表与 anilist_id"]
    F --> G["本地 ID 映射 (优先 bangumi-ext-linker，其次 bangumi-data)"]

    E -- "chinese / japanese" --> H["同时检索本地 bangumi-ext-linker 与 bangumi-data"]
    H --> I["打分、置信度过滤、按 bangumi_id 去重并排序"]

    G --> J{"是否存在有效候选?"}
    I --> J
    J -- "否" --> K["标记分析失败 (可右键改名或手动输入 Bangumi ID)"]
    J -- "是" --> L["默认取第 1 项作为最终 bangumi_id (其余候选支持右键切换)"]

    L --> M["请求 Bangumi API 获取条目详情与海报"]
    M --> N["查询本地 bangumi-link 获取关联动画与首季动画名"]
    N --> O["生成重命名预览"]
```

## 命名模板

默认模板为 `{fs_name_cn}/[{typecode}] [{release}] {name_jp}`，日期格式为 `YYMMDD`。例如 `[Moozzi2] Kyokou Suiri S2` 可生成 `虚构推理/[01] [230108] 虚構推理 Season2`。

| 变量 | 含义 |
| --- | --- |
| `{name_cn}`、`{name_jp}`、`{fs_name_cn}` | 中文名、日文名、首季中文名 |
| `{bangumi_id}`、`{episodes}`、`{score}` | 条目 ID、集数、评分 |
| `{type}`、`{typecode}` | 类型及代码，TV 为 01，剧场版为 02，OVA 和 OAD 为 03 |
| `{release}`、`{release_end}`、`{release_week}` | 首播日期、完结日期、放送星期 |

设置、海报缓存和在线下载的模型数据保存在系统用户配置目录下的 `BangumiNext/`。

开始分析前须下载 `AniTitle`、`BangumiExtLinker`、`bangumi-data` 和 `Bangumi Link` 四项数据。

## 窗口材质

应用会根据当前操作系统自动选择原生窗口材质，不支持时回退为纯色背景：

| 系统 | 窗口材质 | 说明 |
| --- | --- | --- |
| macOS 26 及以上 | Liquid Glass | 使用系统原生液态玻璃材质 |
| macOS 26 以下 | 磨砂玻璃 | 自动降级为磨砂材质 |
| Windows 11 22H2 及以上 | Mica（云母） | 使用系统原生云母材质 |
| Windows 11 21H2 / Windows 10 | 纯色背景 | 低于 Build 22621 时自动回退为纯色背景 |
| Linux | 纯色背景 | 不支持系统材质或系统降低透明度时回退为纯色背景 |

## 开发与打包

安装 Go 和 [just](https://just.systems/)。`go.mod` 指定 Go 工具链和 MyGo CLI 版本，首次运行需要下载依赖。应用名称、版本、图标和输出目录由 `mygo.json` 管理。

| 命令 | 用途 |
| --- | --- |
| `just` | 列出命令 |
| `just dev` | 启动开发窗口并监听源码变化 |
| `just icons` | 从本地 Fluent 图标数据重新生成 MyGo 图标 |
| `just test` | 运行测试 |
| `just check` | 运行测试和 go vet |
| `just build` | 打包当前平台，产物写入 dist/ |
| `just build -skip-dmg` | 在 macOS 上仅生成应用包 |
| `just build -platform windows/amd64,linux/amd64` | 交叉构建 Windows 和 Linux 版本 |

## 反馈

如需要更多功能支持，请在 Issues 中提出，酌情添加

如遇到程序错误，请在 Issues 中详细描述，并告知所用操作系统（Windows 11 or macOS 14.2）

## 致谢

[[AniList APIv2]](https://anilist.gitbook.io/anilist-apiv2-docs) 官方接口，用于检索英文/罗马音动画候选列表

[[Bangumi API]](https://github.com/bangumi/api) 官方接口，用于获取条目详情与海报

[[AniTitle]](https://github.com/nuthx/ani-title) 提供动画发布名标题切分与语言识别 CRF 模型

[[BangumiExtLinker]](https://github.com/Rhilip/BangumiExtLinker) 提供 Bangumi 与 AniList 等跨站 ID 映射及中日文标题数据

[[bangumi-data]](https://github.com/bangumi-data/bangumi-data) 提供番组多语言译名与站点映射补充

[[Bangumi Link]](https://github.com/ekibot/bangumi-link) 提供条目关联图谱，用于查询关联动画

## 免责

本项目代码仅供学习交流，不得用于商业用途，若侵权请联系
