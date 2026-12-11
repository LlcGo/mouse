# Mouse Clicker

桌面定时点击工具：用户用模板保存若干点击点，运行时按各点自己的间隔轮流在 Region 内随机点击。

## Language

**Region**:
屏幕上的一个轴对齐矩形，由位置（左上角）与宽高定义；每次点击在该矩形内部随机取一点。
_Avoid_: 正方形（口语里常混用；正式形状是矩形）, zone, area

**Click Target**:
模板里的一个点击点：Region + 整秒间隔 + 描述。录制顺序为：框选 Region → 填写间隔秒数 → 填写描述。
_Avoid_: 步骤, step, 点位（口语可说点位，正式名用 Click Target）

**Template**:
一套可保存的配置：名字 + 一个或多个 Click Target。同一时间只能选用一个 Template；选中后点「执行」才进入 Click Session。
_Avoid_: profile, preset, 方案

**Click Session**:
当前正在执行的自动点击过程；由当前选用的 Template 驱动，按各 Click Target 自己的间隔轮流点击，按 Esc 结束；结束后程序窗口仍保持打开。每一拍点击前有可见的剩余秒数倒数。
_Avoid_: run, job, task

**Countdown HUD**:
Click Session 进行中、屏幕角落的常置顶小条，显示距下一次点击的剩余整秒，以及即将点击的目标描述。
_Avoid_: 倒计时窗口, 主窗口内倒计时

**Region Picker**:
创建或编辑 Template 时的全屏半透明遮罩；用户拖拽画出 Region。
_Avoid_: 截图工具, overlay（口语可说遮罩，正式名用 Region Picker）
