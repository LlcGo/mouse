# Mouse Clicker

桌面定时点击工具：用户用模板保存屏幕上的可点区域，运行时在选定模板的区域内随机点击。

## Language

**Region**:
屏幕上的一个轴对齐矩形，由位置（左上角）与宽高定义；每次点击在该矩形内部随机取一点。
_Avoid_: 正方形（口语里常混用；正式形状是矩形）, zone, area

**Template**:
一套可保存的配置：名字、一个 Region、点击间隔（用户输入的秒数）。同一时间只能选用一个 Template；选中后点「执行」才进入 Click Session。
_Avoid_: profile, preset, 方案

**Click Session**:
当前正在执行的自动点击过程；由当前选用的 Template 驱动，按 Esc 结束；结束后程序窗口仍保持打开。间隔为整秒；每一拍点击前有可见的剩余秒数倒数。
_Avoid_: run, job, task

**Countdown HUD**:
Click Session 进行中、屏幕角落的常置顶小条，显示距下一次点击的剩余整秒。
_Avoid_: 倒计时窗口, 主窗口内倒计时

**Region Picker**:
创建或编辑 Template 时的全屏半透明遮罩；用户拖拽画出 Region。
_Avoid_: 截图工具, overlay（口语可说遮罩，正式名用 Region Picker）
