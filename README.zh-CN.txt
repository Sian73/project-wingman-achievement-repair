Project Wingman 难度成就修复工具
=================================

版本：0.1.0（简体中文）
作者：朝山霰
制作：由朝山霰使用 OpenAI Codex 辅助设计、实现与测试

用途
----

修复 Project Wingman 当前版本中，原版战役难度成就可能被三个不可游玩任务记录阻塞的问题。

本工具只会修复：

- showfloor01
- showfloor02
- scenario_101

上述三个记录的简单、普通、困难和佣兵难度标志会被设为 true。它们不是原版 21 个可游玩主线任务，因此不会伪造 M1-M21 的真实进度。

本工具不会修改：

- 原版 M1-M21 的真实通关进度
- MF_01-MF_06 的 Frontline 59 通关进度
- 资金、机体、击杀统计
- Conquest 存档
- 其他成就字段

使用方法
--------

1. 完全退出 Project Wingman。
2. 打开 PW-Achievement-Repair.exe。
3. 将 stat.sav 拖入窗口，或点击“选择 stat.sav”。
4. 确认程序显示这是有效的 Project Wingman 存档。
5. 点击“备份并修复”。
6. 看到“修复完成”后关闭程序，从 Steam 启动游戏并继续正常游玩。

默认存档目录：

%LOCALAPPDATA%\ProjectWingman\Saved\SaveGames

备份与回退
----------

备份范围取决于所选存档的位置：

- 若所选 stat.sav 直接位于名为 SaveGames 的目录中，
  程序将备份该目录内的全部常规文件。
- 若所选 stat.sav 位于其他目录中，
  程序将仅备份所选文件，不会备份整个所在目录。

所有备份均保存至：

%LOCALAPPDATA%\PW-Achievement-Repair\Backups\时间戳\

程序会逐文件进行 SHA-256 完整性验证。
备份失败或验证不通过时，不会执行存档修复。

程序会逐文件计算 SHA-256，确认备份和源文件一致后才允许写入。

需要回退时：

1. 完全退出游戏。
2. 打开对应时间戳的备份目录。
3. 将备份的 stat.sav 复制回原 SaveGames 目录并覆盖。

安全设计
--------

- 完全离线，不上传存档。
- 不需要管理员权限。
- 不安装服务、模组或计划任务，不写注册表。
- 不依赖 Node.js、Python 或 .NET Runtime。
- 无法安全识别存档结构时停止写入。
- 使用等长字节补丁，不重新排列或重建存档。
- 写入前后重新解析并验证 SHA-256。
- 重复运行不会继续改变存档。

Frontline 59 说明
-----------------

为避免伪造玩家真实的 DLC 进度，0.1.0 不会修改 MF_01-MF_06，也不会创建不存在的 MF 记录。如果程序检测到 Frontline 59 记录，会在界面和修复报告中注明，但仍只修复三个已确认的不可游玩记录。

免责声明
--------

这是非官方社区工具，与 Sector D2、Humble Games 或 Valve 无关。请保留程序创建的备份。

开源许可
--------

MIT License

Copyright (c) 2026 朝山霰

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
