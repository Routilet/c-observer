# Run with standard Python; GDB APIs are simulated at their decoding boundary.
import codecs
import importlib.util
import pathlib
import sys
import types
import unittest
from unittest.mock import patch

SCRIPT = pathlib.Path(__file__).with_name("gdb_capture.py")

class FakeGDB(types.ModuleType):
    def __init__(self):
        super().__init__("gdb")
        self.setting = "auto"
        self.breakpoints = []
        self.error = RuntimeError

    def parameter(self, name):
        return self.setting

    def host_charset(self):
        return "gbk" if self.setting == "auto" else self.setting

    def execute(self, command):
        self.setting = command.removeprefix("set host-charset ")

    def execute_mi(self, *args):
        def decode(raw):
            return raw.decode(self.host_charset())
        return {"symbols": {"debug": [
            {"fullname": decode("C:/course/文.c".encode("utf-8")),
             "symbols": [{"name": "helper"}]},
            {"fullname": decode("C:/course/原生.c".encode("gbk")),
             "symbols": [{"name": "native_helper"}]},
            {"fullname": "C:/other/文.c", "symbols": [{"name": "wrong"}]},
        ]}}

    def Breakpoint(self, function, internal=False):
        self.breakpoints.append(function)

class HostCharsetTests(unittest.TestCase):
    def setUp(self):
        self.gdb = FakeGDB()
        with patch.dict(sys.modules, {"gdb": self.gdb}):
            spec = importlib.util.spec_from_file_location("capture", SCRIPT)
            self.capture = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(self.capture)
        self.capture._path_module = self.capture.ntpath
        self.capture._opts = {"Directory": "C:/course"}
        self.capture._visible = {"C:/course/文.c", "C:/course/原生.c"}
        windows = patch.object(self.capture.os, "name", "nt")
        windows.start()
        self.addCleanup(windows.stop)
        self.capture._visible_paths = {
            self.capture._path_key(path): path for path in self.capture._visible}
        def mbcs(name):
            if name == "mbcs":
                return codecs.lookup("gbk")
            return None
        codecs.register(mbcs)
        self.addCleanup(codecs.unregister, mbcs)

    def test_mixed_symbol_paths_and_callbacks(self):
        self.capture._visible_function_breakpoints()
        self.assertEqual(self.gdb.breakpoints, ["helper", "native_helper"])
        self.assertEqual(self.gdb.setting, "auto")

    def test_symtab_fullname_is_recovered_and_mapped(self):
        path = "C:/course/文.c"
        symtab = types.SimpleNamespace(fullname=lambda: path.encode("utf-8").decode(self.gdb.host_charset()))
        self.assertEqual(self.capture._symtab_path(symtab), (path, path))
        self.assertEqual(self.gdb.setting, "auto")

    def test_restore_on_non_encoding_error(self):
        def read():
            if self.gdb.setting == "auto":
                raise UnicodeDecodeError("gbk", b"\xa7", 0, 1, "invalid")
            raise RuntimeError("actual debugger failure")
        with self.assertRaisesRegex(RuntimeError, "actual debugger failure"):
            self.capture._host_read(read)
        self.assertEqual(self.gdb.setting, "auto")

if __name__ == "__main__":
    unittest.main()
