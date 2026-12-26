#import <AppKit/AppKit.h>
#import "native.h"

static void row(NSString *arrow, const char *number, const char *unit, CGFloat y, NSDictionary *attrs) {
    NSString *digits = [NSString stringWithUTF8String:number];
    [arrow drawAtPoint:NSMakePoint(0,y) withAttributes:attrs];
    [digits drawAtPoint:NSMakePoint(22.5-[digits sizeWithAttributes:attrs].width,y) withAttributes:attrs];
    [[NSString stringWithUTF8String:unit] drawAtPoint:NSMakePoint(22.5,y) withAttributes:attrs];
}

// MyGo accepts PNG templates and scales them to 18 pt high.
void *drawRates(const char *up,const char *uu,const char *down,const char *du,int *size) {
    @autoreleasepool {
        NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
            pixelsWide:60 pixelsHigh:36 bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES
            isPlanar:NO colorSpaceName:NSDeviceRGBColorSpace bytesPerRow:0 bitsPerPixel:0];
        [NSGraphicsContext saveGraphicsState];
        NSGraphicsContext.currentContext = [NSGraphicsContext graphicsContextWithBitmapImageRep:rep];
        CGContextScaleCTM(NSGraphicsContext.currentContext.CGContext,2,2);
        NSFont *font = [NSFont monospacedDigitSystemFontOfSize:8 weight:NSFontWeightRegular];
        NSDictionary *attrs = @{NSFontAttributeName:font, NSForegroundColorAttributeName:NSColor.blackColor};
        CGFloat y = (9-font.capHeight)/2 + font.descender;
        row(@"↑",up,uu,y+9,attrs);
        row(@"↓",down,du,y,attrs);
        [NSGraphicsContext restoreGraphicsState];
        NSData *png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
        [rep release];
        *size = (int)png.length;
        void *data = malloc(png.length); if (!data) { *size = 0; return NULL; }
        return memcpy(data, png.bytes, png.length);
    }
}

void loginError(const char *message) {
    @autoreleasepool {
        NSAlert *alert = [[NSAlert alloc] init];
        alert.messageText = @"无法更改开机自启设置";
        alert.informativeText = [NSString stringWithUTF8String:message];
        [alert addButtonWithTitle:@"打开登录项设置"];
        [alert addButtonWithTitle:@"取消"];
        if ([alert runModal] == NSAlertFirstButtonReturn)
            [NSWorkspace.sharedWorkspace openURL:[NSURL URLWithString:@"x-apple.systempreferences:com.apple.LoginItems-Settings.extension"]];
        [alert release];
    }
}
