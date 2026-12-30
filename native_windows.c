#define UNICODE
#define _UNICODE
#define _WIN32_WINNT 0x0A00
#include <windows.h>
#include <wchar.h>
#include <stdlib.h>
#include "native.h"
static volatile LONG key;
static HWND toast;
static const UINT msg=WM_APP+31;
static WCHAR text[8192];
static int actions;
static WCHAR *wide(const char *s){
 int n=MultiByteToWideChar(CP_UTF8,0,s,-1,NULL,0); WCHAR *v=calloc(n,sizeof(WCHAR));if(v)MultiByteToWideChar(CP_UTF8,0,s,-1,v,n);return v;
}
static LRESULT CALLBACK proc(HWND w,UINT m,WPARAM a,LPARAM b){
 if(m==WM_HOTKEY){InterlockedExchange(&key,1);return 0;}
 if(m==WM_MOUSEACTIVATE)return MA_NOACTIVATE;
 if(m==WM_LBUTTONUP&&actions){
  int d=GetDpiForWindow(w);if(!d)d=96;
  int x=LOWORD(b)*96/d,y=HIWORD(b)*96/d;
  if(y<=39 && x>=332) ShowWindow(w,SW_HIDE);
  else if(y<=39 && x>=249)InterlockedExchange(&key,2);
  return 0;
 }
 if(m==WM_TIMER){KillTimer(w,1);ShowWindow(w,SW_HIDE);return 0;}
 if(m==msg){
  actions=(int)a;
  LONG_PTR style=GetWindowLongPtr(w,GWL_EXSTYLE);
  SetWindowLongPtr(w,GWL_EXSTYLE,actions?(style & ~WS_EX_TRANSPARENT):(style|WS_EX_TRANSPARENT));
  wcsncpy(text,(WCHAR*)b,8191);free((void*)b);
  if(!*text){ShowWindow(w,SW_HIDE);return 0;}
  MONITORINFO i={.cbSize=sizeof(i)};GetMonitorInfo(MonitorFromWindow(GetForegroundWindow(),MONITOR_DEFAULTTOPRIMARY),&i);
  int d=GetDpiForWindow(w);if(!d)d=96;
  int width=380*d/96,height=138*d/96;
  SetWindowPos(w,HWND_TOPMOST,i.rcWork.right-width-20,i.rcWork.top+24,width,height,SWP_NOACTIVATE|SWP_SHOWWINDOW);
  InvalidateRect(w,NULL,TRUE);SetTimer(w,1,actions?12000:7000,NULL);return 0;
 }
 if(m==WM_PAINT){
  PAINTSTRUCT p;HDC dc=BeginPaint(w,&p);RECT r;GetClientRect(w,&r);
  HBRUSH bg=CreateSolidBrush(RGB(19,26,39));FillRect(dc,&r,bg);DeleteObject(bg);
  SetBkMode(dc,TRANSPARENT);int d=GetDpiForWindow(w);int pad=16*d/96;
  r.left+=pad;r.top+=pad;r.right-=pad;r.bottom-=pad/2;
  HFONT f=CreateFont(-13*d/96,0,0,0,700,0,0,0,DEFAULT_CHARSET,0,0,CLEARTYPE_QUALITY,0,L"Segoe UI");
  HGDIOBJ old=SelectObject(dc,f);SetTextColor(dc,RGB(101,234,201));DrawText(dc,L"KOTO RELAY   /   JA - EN",-1,&r,DT_SINGLELINE);
  if(actions){
   RECT c=r;c.left=252*d/96;c.right=332*d/96;
   DrawText(dc,actions==2?L"コピー":L"Copy",-1,&c,DT_CENTER|DT_SINGLELINE);
   c.left=332*d/96;c.right=373*d/96;DrawText(dc,L"×",-1,&c,DT_CENTER|DT_SINGLELINE);
  }
  r.top+=26*d/96;HFONT body=CreateFont(-17*d/96,0,0,0,500,0,0,0,DEFAULT_CHARSET,0,0,CLEARTYPE_QUALITY,0,L"Segoe UI");
  SelectObject(dc,body);SetTextColor(dc,RGB(249,251,255));DrawText(dc,text,-1,&r,DT_WORDBREAK|DT_END_ELLIPSIS|DT_NOPREFIX);
  SelectObject(dc,old);DeleteObject(f);DeleteObject(body);EndPaint(w,&p);return 0;
 }
 return DefWindowProc(w,m,a,b);
}
static DWORD WINAPI loop(LPVOID p){
 WNDCLASS c={.lpfnWndProc=proc,.hInstance=GetModuleHandle(NULL),.lpszClassName=L"KotoRelayNotice"};
 RegisterClass(&c);
 toast=CreateWindowEx(WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE|WS_EX_LAYERED|WS_EX_TRANSPARENT,c.lpszClassName,L"",WS_POPUP,0,0,380,130,NULL,NULL,c.hInstance,NULL);
 SetLayeredWindowAttributes(toast,0,248,LWA_ALPHA);
 if(!RegisterHotKey(toast,42,MOD_CONTROL|MOD_SHIFT|MOD_NOREPEAT,'E'))InterlockedExchange(&key,-1);
 MSG m;while(GetMessage(&m,NULL,0,0)>0){TranslateMessage(&m);DispatchMessage(&m);}return 0;
}
void krInit(void){HANDLE t=CreateThread(NULL,0,loop,NULL,0,NULL);if(t)CloseHandle(t);}
int krHot(void){return InterlockedExchange(&key,0);}
unsigned long krFocus(void){DWORD pid=0;GetWindowThreadProcessId(GetForegroundWindow(),&pid);return pid;}
int krModifier(void){return (GetAsyncKeyState(VK_CONTROL)&0x8000)!=0;}
void krToast(const char *s,int actions){WCHAR *v=wide(s);if(v&&(!toast||!PostMessage(toast,msg,actions,(LPARAM)v)))free(v);}
unsigned long long krSeq(void){return GetClipboardSequenceNumber();}
int krDiscord(void){
 DWORD pid;GetWindowThreadProcessId(GetForegroundWindow(),&pid);
 HANDLE h=OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION,FALSE,pid);if(!h)return 0;
 WCHAR p[1024];DWORD n=1024;BOOL ok=QueryFullProcessImageName(h,0,p,&n);CloseHandle(h);
 if(!ok)return 0;
 WCHAR *f=wcsrchr(p,L'\\');if(!f)return 0;f++;
 return !_wcsicmp(f,L"Discord.exe")||!_wcsicmp(f,L"DiscordPTB.exe")||!_wcsicmp(f,L"DiscordCanary.exe");
}
int krGame(void){
 HWND w=GetForegroundWindow();if(!w||w==GetShellWindow()||w==GetDesktopWindow()||IsIconic(w))return 0;
 WCHAR cls[128]={0};GetClassName(w,cls,128);if(!wcscmp(cls,L"WorkerW")||!wcscmp(cls,L"Progman"))return 0;
 MONITORINFO i={.cbSize=sizeof(i)};RECT r;GetMonitorInfo(MonitorFromWindow(w,MONITOR_DEFAULTTOPRIMARY),&i);
 if(!GetClientRect(w,&r))return 0;
 return r.right>=i.rcMonitor.right-i.rcMonitor.left && r.bottom>=i.rcMonitor.bottom-i.rcMonitor.top;
}
char *krRead(void){
 if(!IsClipboardFormatAvailable(CF_UNICODETEXT)||!OpenClipboard(NULL))return NULL;
 HANDLE h=GetClipboardData(CF_UNICODETEXT);char *out=NULL;
 if(h&&GlobalSize(h)<=524288){
  WCHAR *v=GlobalLock(h);
  if(v){int n=(int)wcsnlen(v,GlobalSize(h)/2);int len=WideCharToMultiByte(CP_UTF8,0,v,n,NULL,0,NULL,NULL);
   out=calloc(len+1,1);if(out)WideCharToMultiByte(CP_UTF8,0,v,n,out,len,NULL,NULL);GlobalUnlock(h);}
 }
 CloseClipboard();return out;
}
unsigned long long krCopy(const char *s,unsigned long long expected){
 WCHAR *v=wide(s);if(!v)return 0;
 size_t n=(wcslen(v)+1)*sizeof(WCHAR);HGLOBAL h=GlobalAlloc(GMEM_MOVEABLE,n);void *dest=h?GlobalLock(h):NULL;
 if(!dest){free(v);if(h)GlobalFree(h);return 0;}memcpy(dest,v,n);GlobalUnlock(h);free(v);
 if(!toast||!OpenClipboard(toast)){GlobalFree(h);return 0;}
 BOOL ok=(!expected||expected==krSeq())&&EmptyClipboard()&&SetClipboardData(CF_UNICODETEXT,h);
 unsigned long long result=ok?krSeq():0;CloseClipboard();if(!ok)GlobalFree(h);return result;
}
