Project Wingman 难度成就修复工具
=================================

版本：0.1.0（简体中文实现版）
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
2. 找到 stat.sav。默认目录为：

   %LOCALAPPDATA%\ProjectWingman\Saved\SaveGames

   可以按 Win+R，粘贴以上路径并回车。

3. 打开 PW-Achievement-Repair.exe。
4. 将 stat.sav 拖入窗口，或者点击“选择 stat.sav”。
5. 确认程序显示这是有效的 Project Wingman 存档。
6. 点击“备份并修复”。
7. 看到“修复完成”后关闭程序，从 Steam 启动游戏并继续正常游玩。

备份与回退
----------

修改前，程序会把整个 SaveGames 目录备份到：

%LOCALAPPDATA%\PW-Achievement-Repair\Backups\时间戳\

程序会逐文件计算 SHA-256，确认备份和源文件一致后才允许写入。

需要回退时：

1. 完全退出游戏。
2. 打开对应时间戳的备份目录。
3. 将备份的 stat.sav 复制回原 SaveGames 目录并覆盖。

安全设计
--------

- 完全离线，不上传存档。
- 不需要管理员权限。
- 不安装服务、模组或计划任务。
- 不写注册表。
- 不依赖 Node.js、Python 或 .NET Runtime。
- 无法安全识别存档结构时停止写入。
- 使用等长字节补丁，不重新排列或重建存档。
- 写入前后重新解析并验证 SHA-256。
- 重复运行不会继续改变存档。

Frontline 59 说明
-----------------

当前公开资料对于 MF_01-MF_06 是否会阻塞原版难度成就尚无一致结论。为避免伪造玩家真实的 DLC 进度，0.1.0 不会修改这些字段，也不会创建不存在的 MF 记录。

如果程序检测到 Frontline 59 记录，会在界面和修复报告中注明，但仍只修复三个已确认的不可游玩记录。

免责声明
--------

这是非官方社区工具，与 Sector D2、Humble Games 或 Valve 无关。请保留程序创建的备份。
