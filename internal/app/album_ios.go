package app

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework UIKit
#import <UIKit/UIKit.h>
#include <stdlib.h>
static void showAlbum(char *address) {
	NSURL *url = [NSURL URLWithString:[NSString stringWithUTF8String:address]];
	dispatch_async(dispatch_get_main_queue(), ^{
		[[UIApplication sharedApplication] openURL:url options:@{} completionHandler:nil];
	});
}
*/
import "C"
import "unsafe"

func platformOpenAlbum(url string) {
	s := C.CString(url)
	defer C.free(unsafe.Pointer(s))
	C.showAlbum(s)
}
