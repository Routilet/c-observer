package engine

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strconv"
 "strings"
 "testing"
 "time"

 "github.com/Routilet/c-observer/internal/observer"
)

// Reproduce the Chinese host encoding even on an English hosted runner.
// GCC emits UTF-8 logical source names in DWARF; the physical input stays
// ASCII so this tests metadata decoding rather than Windows file APIs.
func TestRealGDBGBKHostUTF8DWARF(t *testing.T){
 if runtime.GOOS!="windows"||os.Getenv("C_OBSERVER_REAL_GDB")!="1"{t.Skip("requires Windows real GDB")}
 gcc,err:=exec.LookPath("gcc");if err!=nil{t.Fatal(err)}
 debugger,err:=exec.LookPath("gdb");if err!=nil{t.Fatal(err)}
 dir:=t.TempDir()
 source:=filepath.Join(dir,"source.c")
 logical:=filepath.Join(dir,"文.c")
 program:=filepath.Join(dir,"program.exe")
 script:=filepath.Join(dir,"capture.py")
 body:="#line 1 \"文.c\"\nint helper(int x){return x+1;}\nint main(void){int x=1; x=helper(x); return x-2;}\n"
 if err=os.WriteFile(source,[]byte(body),0600);err!=nil{t.Fatal(err)}
 if err=os.WriteFile(logical,[]byte(body),0600);err!=nil{t.Fatal(err)}
 if err=os.WriteFile(script,gdbCapture,0600);err!=nil{t.Fatal(err)}
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,gcc,"-g","-O0",source,"-o",program);cmd.Dir=dir
 if out,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("compile: %v %s",err,out)}
 m,err:=startMI(debugger,dir);if err!=nil{t.Fatal(err)}
 defer m.close()
 request:=func(command string){t.Helper();if err:=m.request(ctx,command);err!=nil{t.Fatalf("%s: %v",command,err)}}
 request("-gdb-set confirm off")
 request("-file-exec-and-symbols "+strconv.Quote(filepath.ToSlash(program)))
 request("-gdb-set host-charset GBK")
 opts:=gdbOptions{Source:source,Files:[]string{source,logical},Directory:dir,Depth:2,Nodes:100,Array:16}
 data,err:=json.Marshal(opts);if err!=nil{t.Fatal(err)}
 init:="python exec(compile(open("+strconv.QuoteToASCII(script)+", encoding='utf-8').read(), "+strconv.QuoteToASCII(script)+", 'exec')); observer_init(__import__('base64').b64decode("+strconv.Quote(base64.StdEncoding.EncodeToString(data))+").decode('utf-8'))"
 request(miConsole(init))
 request(miConsole("python print('HOST:'+gdb.host_charset())"))
 if !strings.Contains(strings.ToLower(m.console),"host:gbk"){t.Fatalf("host charset not restored: %q",m.console)}
 request("-exec-run")
 stop,err:=m.stop(ctx);if err!=nil||!strings.Contains(stop,"breakpoint-hit"){t.Fatalf("main stop: %v %s",err,stop)}
 request(miConsole("python observer_capture()"))
 _,payload,ok:=strings.Cut(m.console,"COBS:");if !ok{t.Fatalf("no capture: %s",m.console)}
 payload,_,_=strings.Cut(payload,"\n")
 var snapshot observer.Snapshot
 if err=json.Unmarshal([]byte(payload),&snapshot);err!=nil{t.Fatal(err)}
 if snapshot.Location.Function!="main"||!strings.EqualFold(filepath.Clean(snapshot.Location.File),filepath.Clean(logical)){t.Fatalf("wrong source identity: %+v",snapshot.Location)}
 request("-exec-continue")
 stop,err=m.stop(ctx);if err!=nil||!strings.Contains(stop,"breakpoint-hit"){t.Fatalf("helper stop: %v %s",err,stop)}
 request(miConsole("python observer_capture()"))
 _,payload,ok=strings.Cut(m.console,"COBS:");if !ok{t.Fatalf("no helper capture: %s",m.console)}
 payload,_,_=strings.Cut(payload,"\n")
 if err=json.Unmarshal([]byte(payload),&snapshot);err!=nil{t.Fatal(err)}
 if snapshot.Location.Function!="helper"||!strings.EqualFold(filepath.Clean(snapshot.Location.File),filepath.Clean(logical)){t.Fatalf("wrong callback identity: %+v",snapshot.Location)}
}
