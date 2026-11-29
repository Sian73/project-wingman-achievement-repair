# Project Wingman Difficulty Achievement Repair v0.1.0

## 简体中文

用于修复《Project Wingman》战役难度成就可能被隐藏任务记录阻塞的问题。

用户需要手动将存档文件拖入窗口，或通过文件选择器手动选择文件。本工具不会自动查找或选择存档。

本工具只修改以下三个不可游玩任务记录：

- showfloor01
- showfloor02
- scenario_101

不会修改 M1-M21 或 MF_01-MF_06 的真实通关进度，也不会修改资金、机体、击杀统计、Conquest 存档或其他成就字段。

### 安全措施

- 如果所选文件直接位于名为 SaveGames 的目录内，备份该目录内的全部常规文件；否则仅备份所选文件
- 使用 SHA-256 逐一校验备份文件与源文件
- 回退时将备份中的被修复文件恢复到执行修复时的原始位置
- 仅执行等长的 00 → 01 字节修改
- 无法安全解析时停止写入
- 重复运行不会继续修改存档
- 完全离线，无额外运行库依赖

## English

Repairs a Project Wingman save condition where campaign difficulty achievements can be blocked by hidden mission records.

The user manually drops a save file onto the window or chooses it with the file picker. The tool does not search for or select a save automatically.

Only the following unplayable records are modified:

- showfloor01
- showfloor02
- scenario_101

Real M1-M21 and MF_01-MF_06 progress, credits, aircraft, kill statistics, Conquest saves, and unrelated achievement fields are not modified.

### Safety measures

- If the selected file is directly inside a directory named SaveGames, every regular file in that directory is backed up; otherwise, only the selected file is backed up
- Each backed-up file is verified against its source with SHA-256
- To roll back, restore the backed-up repaired file to the original location from which it was repaired
- Only fixed-length 00 → 01 byte changes are made
- Writing stops if the save cannot be parsed safely
- Repeated runs do not keep modifying the save
- Fully offline with no additional runtime dependencies

## Author and license

Author: 朝山霰

Designed, implemented, and tested by 朝山霰 with the assistance of OpenAI Codex.

Released under the MIT License.

This is an unofficial community project and is not affiliated with Sector D2, Humble Games, Valve, or OpenAI.

The executable is currently unsigned. Windows may identify the publisher as unknown. Verify the SHA-256 checksums before running it.
