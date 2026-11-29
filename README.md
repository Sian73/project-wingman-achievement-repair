# Project Wingman Difficulty Achievement Repair

An offline Windows utility that safely repairs the hidden mission flags known to block difficulty achievements in *Project Wingman*.

用于安全修复《Project Wingman》难度通关成就被隐藏任务记录阻塞问题的 Windows 离线工具。

The user manually chooses one save file with the file picker or drops it onto the window; the tool does not search for or select a save automatically.

用户需要通过文件选择器手动选择一个存档文件，或将其拖入窗口；本工具不会自动查找或选择存档。

## Scope / 修复范围

The tool changes only the Easy, Normal, Hard, and Mercenary flags belonging to these three unplayable records:

本工具只会修改以下三个不可游玩记录的简单、普通、困难与佣兵难度标志：

- `showfloor01`
- `showfloor02`
- `scenario_101`

It does not modify real M1–M21 or MF_01–MF_06 completion progress, credits, aircraft, kill statistics, Conquest saves, or unrelated achievement fields.

它不会修改 M1–M21 或 MF_01–MF_06 的真实通关进度，也不会修改资金、机体、击杀统计、Conquest 存档或其他成就字段。

## Safety / 安全设计

- If the selected file is directly inside a directory named `SaveGames`, every regular file in that directory is backed up. Otherwise, only the selected file is backed up. / 如果所选文件直接位于名为 `SaveGames` 的目录内，程序会备份该目录内的全部常规文件；否则只备份所选文件。
- Every backed-up file is verified against its source with SHA-256 before the selected save is written. / 写入所选存档前，程序会使用 SHA-256 逐一校验备份文件与源文件。
- To roll back, exit the game and restore the backed-up selected file to the original location from which it was repaired. / 需要回退时，先退出游戏，再将备份中的所选文件恢复到执行修复时的原始位置。
- Strict UE4.27 GVAS structure validation / 严格验证 UE4.27 GVAS 存档结构
- Fixed-length `00 -> 01` byte patches only / 仅执行等长的 `00 -> 01` 字节补丁
- Atomic replacement followed by parsing and hash verification / 原子替换后重新解析并校验哈希
- No network access, installer, administrator rights, or external runtime / 无网络访问、安装程序、管理员权限或外部运行库需求
- Idempotent: a repaired save is not written again / 可重复运行：已修复的存档不会被再次写入

## Download / 下载

Download the appropriate language package from the repository's **Releases** page. Each package contains the standalone Windows executable and its matching README.

请在仓库的 **Releases** 页面下载对应语言版本。每个压缩包仅包含独立 Windows 程序与对应说明。

## Build / 构建

Requirements: Go 1.27 or later on Windows.

```powershell
go build -trimpath -ldflags "-s -w -H=windowsgui" -o PW-Achievement-Repair.exe .
go build -trimpath -tags lang_en_us -ldflags "-s -w -H=windowsgui" -o PW-Achievement-Repair-en-US.exe .
```

The default build is Simplified Chinese. The `lang_en_us` build tag produces the English version.

## Authorship / 作者与制作

- Author / 作者：**朝山霰**
- Created with / 使用：**OpenAI Codex**

This project was designed, implemented, and tested by 朝山霰 with the assistance of OpenAI Codex. Codex is identified as the development tool, not as a copyright holder.

本项目由朝山霰使用 OpenAI Codex 辅助设计、实现与测试。Codex 作为制作工具注明，不列为版权所有者。

## License / 许可证

Licensed under the [MIT License](LICENSE).

Copyright (c) 2026 朝山霰.

This is an unofficial community project and is not affiliated with Sector D2, Humble Games, Valve, or OpenAI.
