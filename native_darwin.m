#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#include "native.h"
#include <stdatomic.h>
static NSPasteboard *isolated;
static NSPasteboard *pasteboard(void){return isolated?:[NSPasteboard generalPasteboard];}
static _Atomic int hot;
static NSPanel *panel;
static NSInteger serial;
static void ui(void (^f)(void)){if([NSThread isMainThread]) f();else dispatch_sync(dispatch_get_main_queue(),f);}
static OSStatus key(EventHandlerCallRef c,EventRef ev,void *ctx){
 EventHotKeyID id;
 if(GetEventParameter(ev,kEventParamDirectObject,typeEventHotKeyID,NULL,sizeof id,NULL,&id)==noErr && id.signature=='KRly'){atomic_store(&hot,1);return noErr;}
 return eventNotHandledErr;
}
void krInit(void){
 ui(^{
 if([NSProcessInfo.processInfo.arguments containsObject:@"--ui-test"]){isolated=[[NSPasteboard pasteboardWithUniqueName] retain];return;}
 EventTypeSpec spec={kEventClassKeyboard,kEventHotKeyPressed};
 InstallApplicationEventHandler(key,1,&spec,NULL,NULL);
 EventHotKeyRef ref; EventHotKeyID id={'KRly',1};
 if(RegisterEventHotKey(kVK_ANSI_E,cmdKey|shiftKey,id,GetApplicationEventTarget(),0,&ref)!=noErr) atomic_store(&hot,-1);
 });
}
int krHot(void){return atomic_exchange(&hot,0);}
int krDiscord(void){@autoreleasepool{
 NSString *bid=[[[NSWorkspace sharedWorkspace] frontmostApplication] bundleIdentifier].lowercaseString;
 return [bid isEqual:@"com.hnc.discord"]||[bid isEqual:@"com.hnc.discordptb"]||[bid isEqual:@"com.hnc.discordcanary"];
}}
int krGame(void){@autoreleasepool{
 // Game Controller and Game Center clients are not reliably enumerable. Identify common game hosts.
 NSRunningApplication *app=[[NSWorkspace sharedWorkspace] frontmostApplication];
 NSString *p=app.executableURL.path.lowercaseString;
 return p && ([p containsString:@"/steamapps/common/"]||[p containsString:@"/minecraft/"]||[p containsString:@"/epic games/"]);
}}
unsigned long long krSeq(void){@autoreleasepool{return (unsigned long long)pasteboard().changeCount;}}
char* krRead(void){@autoreleasepool{
 NSPasteboard *p=pasteboard();
 if([p.types containsObject:@"org.nspasteboard.ConcealedType"]||[p.types containsObject:@"org.nspasteboard.TransientType"])return NULL;
 NSString *s=[p stringForType:NSPasteboardTypeString];
 return s && s.length<=262144 ? strdup(s.UTF8String):NULL;
}}
unsigned long long krCopy(const char *s,unsigned long long expected){@autoreleasepool{
 NSPasteboard *p=pasteboard();
 if(expected && krSeq()!=expected)return 0;
 [p clearContents];return [p setString:[NSString stringWithUTF8String:s] forType:NSPasteboardTypeString]?krSeq():0;
}}
unsigned long krFocus(void){@autoreleasepool{return NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier;}}
int krModifier(void){return (NSEvent.modifierFlags & NSEventModifierFlagCommand)!=0;}
@interface KRButtons:NSObject
+(void)copyAnswer:(id)sender;
+(void)dismiss:(id)sender;
@end
@implementation KRButtons
+(void)copyAnswer:(id)sender{atomic_store(&hot,2);}
+(void)dismiss:(id)sender{[panel orderOut:nil];}
@end
void krToast(const char *s,int actions){
 NSString *v=[[NSString alloc]initWithUTF8String:s];
 dispatch_async(dispatch_get_main_queue(),^{
 if(!panel){
 panel=[[NSPanel alloc]initWithContentRect:NSMakeRect(0,0,360,100) styleMask:NSWindowStyleMaskBorderless|NSWindowStyleMaskNonactivatingPanel backing:NSBackingStoreBuffered defer:NO];
 panel.level=NSFloatingWindowLevel;panel.opaque=NO;panel.backgroundColor=NSColor.clearColor;
 panel.hasShadow=YES;panel.ignoresMouseEvents=YES;panel.hidesOnDeactivate=NO;
 panel.collectionBehavior=NSWindowCollectionBehaviorCanJoinAllSpaces|NSWindowCollectionBehaviorFullScreenAuxiliary;
 panel.contentView.wantsLayer=YES;panel.contentView.layer.cornerRadius=15;
 panel.contentView.layer.backgroundColor=[NSColor colorWithSRGBRed:.07 green:.10 blue:.15 alpha:.97].CGColor;
 }
 NSInteger token=++serial;
 if(v.length==0){[panel orderOut:nil];return;}
 for(NSView *sub in [[panel.contentView.subviews copy] autorelease])[sub removeFromSuperview];
 NSRect screen=NSScreen.mainScreen.visibleFrame;
 NSTextField *label=[NSTextField wrappingLabelWithString:v];
 label.font=[NSFont systemFontOfSize:16 weight:NSFontWeightMedium];label.textColor=NSColor.whiteColor;
 label.maximumNumberOfLines=8;label.lineBreakMode=NSLineBreakByWordWrapping;
 CGFloat h=MIN(176,MAX(24,[label.cell cellSizeForBounds:NSMakeRect(0,0,330,1000)].height+5));
 [panel setFrame:NSMakeRect(NSMaxX(screen)-392,NSMaxY(screen)-h-86,370,h+60) display:NO];
 NSTextField *title=[NSTextField labelWithString:@"KOTO RELAY   /   JA ⇄ EN"];
 title.font=[NSFont boldSystemFontOfSize:12];title.textColor=[NSColor colorWithSRGBRed:.40 green:.91 blue:.78 alpha:1];
 title.frame=NSMakeRect(18,h+26,330,18);label.frame=NSMakeRect(18,13,334,h);
 panel.ignoresMouseEvents=actions==0;
 if(actions){
  NSButton *copy=[NSButton buttonWithTitle:actions==2?@"コピー":@"Copy" target:[KRButtons class] action:@selector(copyAnswer:)];
  NSButton *close=[NSButton buttonWithTitle:@"×" target:[KRButtons class] action:@selector(dismiss:)];
  copy.frame=NSMakeRect(237,h+20,83,30);close.frame=NSMakeRect(319,h+20,39,30);
  copy.bezelStyle=NSBezelStyleRounded;close.bezelStyle=NSBezelStyleRounded;
  title.frame=NSMakeRect(18,h+26,210,18);
  [panel.contentView addSubview:copy];[panel.contentView addSubview:close];
 }
 [panel.contentView addSubview:title];[panel.contentView addSubview:label];[panel orderFrontRegardless];
 dispatch_after(dispatch_time(DISPATCH_TIME_NOW,(actions?12:7)*NSEC_PER_SEC),dispatch_get_main_queue(),^{if(serial==token)[panel orderOut:nil];});
 });
 [v release];
}
