# C Observer 0.3.1-beta.2

仅供 next 通道测试；稳定版 latest 仍为 0.3.0。

- 修复 Windows GDB 内嵌 Python 读取混合 UTF-8/GBK 调试元数据时的 UnicodeDecodeError，保留完整路径匹配及函数断点，读取后恢复原 host-charset。
- 增加 Python 异常堆栈，便于实机诊断。
- 强制 GBK host-charset 的真实 Windows GDB UTF-8 DWARF 回归测试已通过。
- 继承 beta.1 的共享临时目录与关于信息。

仍需中文用户名、英文源码路径及课程实际 GCC/GDB 环境验收；未修改 Windows 系统编码或目标程序字符集。
