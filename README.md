# Project Wingman Difficulty Achievement Repair

An offline Windows utility that safely repairs the hidden mission flags known to block difficulty achievements in *Project Wingman*.

用于安全修复《Project Wingman》难度通关成就被隐藏任务记录阻塞问题的 Windows 离线工具。

## Scope / 修复范围

The tool changes only the Easy, Normal, Hard, and Mercenary flags belonging to these three unplayable records:

本工具只会修改以下三个不可游玩记录的简单、普通、困难与佣兵难度标志：

- `showfloor01`
- `showfloor02`
- `scenario_101`

It does not modify real M1–M21 or MF_01–MF_06 completion progress, credits, aircraft, kill statistics, Conquest saves, or unrelated achievement fields.

它不会修改 M1–M21 或 MF_01–MF_06 的真实通关进度，也不会修改资金、机体、击杀统计、Conquest 存档或其他成就字段。

## Safety / 安全设计

The backup scope depends on the location of the selected save:

- Full `SaveGames` directory backup when the selected save is located directly inside a `SaveGames` folder; otherwise, only the selected save file is backed up. All backed-up files are verified using SHA-256.
- 当所选存档直接位于 `SaveGames` 目录内时，备份该目录内的全部文件；否则仅备份所选存档文件。所有备份文件均经过 SHA-256 完整性验证。

- 备份范围取决于所选存档的位置：

- 若所选 stat.sav 直接位于名为 SaveGames 的目录中，
  程序将备份该目录内的全部常规文件。
- 若所选 stat.sav 位于其他目录中，
  程序将仅备份所选文件，不会备份整个所在目录。

所有备份均保存至：

%LOCALAPPDATA%\PW-Achievement-Repair\Backups\时间戳\

程序会逐文件进行 SHA-256 完整性验证。
备份失败或验证不通过时，不会执行存档修复。

All backups are stored in:

%LOCALAPPDATA%\PW-Achievement-Repair\Backups\timestamp\

Each backed-up file is verified using SHA-256.
If backup creation or verification fails, the repair is aborted.
- Strict UE4.27 GVAS structure validation
- Fixed-length `00 -> 01` byte patches only
- Atomic replacement followed by parsing and hash verification
- No network access, installer, administrator rights, or external runtime
- Idempotent: a repaired save is not written again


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
