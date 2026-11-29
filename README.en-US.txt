Project Wingman Difficulty Achievement Repair
=============================================

Version: 0.1.0 (English)
Author: 朝山霰
Created by 朝山霰 with OpenAI Codex assisting design, implementation, and testing.

Purpose
-------

Repairs a Project Wingman save condition where base-campaign difficulty achievements can be blocked by three unplayable mission records.

The tool changes only these records:

- showfloor01
- showfloor02
- scenario_101

Their Easy, Normal, Hard, and Mercenary flags are set to true. These are not any of the 21 playable base-campaign missions, so the tool does not fabricate real M1-M21 progress.

The tool does not modify:

- Actual completion progress for base-campaign M1-M21
- Frontline 59 completion progress for MF_01-MF_06
- Credits, aircraft, or kill statistics
- Conquest saves
- Other achievement fields

How to use
----------

1. Exit Project Wingman completely.
2. Open PW-Achievement-Repair.exe.
3. Manually drop stat.sav onto the window, or click "Choose stat.sav" and select the file yourself. The program does not search for or select a save automatically.
4. Confirm that the program identifies it as a valid Project Wingman save.
5. Click "Back Up and Repair".
6. After "Repair complete" appears, close the tool, launch the game from Steam, and continue playing normally.

Default save directory:

%LOCALAPPDATA%\ProjectWingman\Saved\SaveGames

Backup and rollback
-------------------

Before writing, the program chooses the backup scope from the selected file's location:

- If the selected file is directly inside a directory named SaveGames, every regular file in that directory is backed up.
- Otherwise, only the selected file is backed up.

The backup is stored under:

%LOCALAPPDATA%\PW-Achievement-Repair\Backups\timestamp\

Every backed-up file is checked against its source with SHA-256. The selected save is not written unless the backup matches the source.

To roll back:

1. Exit the game completely.
2. Open the matching timestamped backup directory.
3. Restore the backed-up repaired file to the original location from which it was repaired, overwriting the current file.

Safety design
-------------

- Fully offline; the save is never uploaded.
- No administrator rights required.
- Installs no service, mod, scheduled task, or registry entry.
- Requires no Node.js, Python, or .NET Runtime.
- Stops without writing if the save structure cannot be identified safely.
- Uses fixed-length byte patches; it does not rearrange or rebuild the save.
- Re-parses the save and verifies SHA-256 before and after writing.
- Repeated runs do not keep changing the save.

Frontline 59
------------

To avoid fabricating real DLC progress, version 0.1.0 does not modify MF_01-MF_06 and does not create missing MF records. If Frontline 59 records are present, the interface and repair report mention them, but the tool still repairs only the three confirmed unplayable records.

Disclaimer
----------

This is an unofficial community tool and is not affiliated with Sector D2, Humble Games, or Valve. Keep the backup created by the program.

Open-source license
-------------------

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
