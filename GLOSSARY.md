# Mouse Clicker

桌面定时点击工具：用户用模板保存点击点，运行时按模板回放。支持手动框选与自动识别录制两种建模板方式。

## Language

**Region**:
屏幕上的一个轴对齐矩形，由位置（左上角）与宽高定义；手动模式下每次点击在该矩形内部随机取一点。
_Avoid_: 正方形（口语里常混用；正式形状是矩形）, zone, area

**Click Target**:
模板里的一个点击点。手动模式：Region + 整秒间隔 + 描述。自动识别模式：精确坐标 + 距上一次操作的毫秒延迟 + 描述。
_Avoid_: 步骤, step, 点位（口语可说点位，正式名用 Click Target）

**Template**:
一套可保存的配置：名字、模式（手动 / 自动识别）、一个或多个 Click Target。同一时间只能选用一个 Template；选中后点「执行」才进入 Click Session。
_Avoid_: profile, preset, 方案

**Auto Record**:
新建模板时的自动识别模式：开启后记录用户每一次鼠标左键点击的位置与时间间隔，按空格结束并保存；执行时按相同节奏回放。
_Avoid_: 宏录制（口语可说录制）, learn mode

**Click Session**:
当前正在执行的自动点击过程；由当前选用的 Template 驱动，按 Esc 结束；结束后程序窗口仍保持打开。
_Avoid_: run, job, task

**测试模式 (Exec Test)**:
应用默认待命状态；点「测试模式」开始后，鼠标会真实移到点击位置并留在那里，方便核对点位。
_Avoid_: 调试模式, debug mode

**挂机模式 (Exec Idle)**:
仅在用户明确点「挂机模式」后进入。尽量不打断用户：优先向目标窗口发点击消息（光标不动）；失败则极短移过去点一下再立刻回来。
_Avoid_: 无感模式, 静默模式

**Countdown HUD**:
屏幕角落的常置顶小条：开始运行时可显示剩余等待与目标描述。用户点 X 关闭后保持关闭，只有点「显示倒计时」才会再出现。
_Avoid_: 倒计时窗口, 主窗口内倒计时

**Region Picker**:
手动创建模板时的全屏半透明遮罩；用户拖拽画出 Region。
_Avoid_: 截图工具, overlay（口语可说遮罩，正式名用 Region Picker）
