//go:build darwin

#include <CoreFoundation/CoreFoundation.h>
#include <CoreMIDI/CoreMIDI.h>
#include <IOKit/IOKitLib.h>
#include <pthread.h>
#include <stdlib.h>
#include <string.h>

#ifndef __INTELLISENSE__
#include "_cgo_export.h"
#else
#include <stddef.h>
#include <stdint.h>
typedef uintptr_t GoUintptr;
typedef ptrdiff_t GoInt;
extern void goMIDIPacketCallback(unsigned char status, unsigned char note, unsigned char velocity);
extern void goMIDISetupChangedCallback(void);
#endif

enum { NOVATION_USB_VENDOR_ID = 0x1235 };

static MIDIClientRef gClient = 0;
static MIDIPortRef gOutPort = 0;
static MIDIPortRef gInPort = 0;
static MIDIEndpointRef gConnectedSource = 0;
static pthread_mutex_t gMidiLock = PTHREAD_MUTEX_INITIALIZER;

typedef struct {
	MIDISysexSendRequest req;
	unsigned char *buf;
	volatile int done;
} SysexContext;

static void sysexCompletionProc(MIDISysexSendRequest *request) {
	SysexContext *ctx = (SysexContext *)request->completionRefCon;
	if (ctx != NULL) {
		free(ctx->buf);
		free(ctx);
	}
}

static void midiNotifyCallback(const MIDINotification *message, void *refCon) {
	if (message == NULL) {
		return;
	}
	if (message->messageID == kMIDIMsgSetupChanged ||
		message->messageID == kMIDIMsgObjectAdded ||
		message->messageID == kMIDIMsgObjectRemoved) {
		goMIDISetupChangedCallback();
	}
}

static void midiReadProc(const MIDIPacketList *pktlist, void *readProcRefCon, void *srcConnRefCon) {
	if (pktlist == NULL) {
		return;
	}
	const MIDIPacket *packet = &pktlist->packet[0];
	for (UInt32 i = 0; i < pktlist->numPackets; i++) {
		if (packet->length >= 3) {
			goMIDIPacketCallback(packet->data[0], packet->data[1], packet->data[2]);
		}
		packet = MIDIPacketNext(packet);
	}
}

void startCoreMIDIRunLoop(void) {
	pthread_mutex_lock(&gMidiLock);
	if (gClient == 0) {
		MIDIClientCreate(CFSTR("LaunchpadCoreMIDIClient"), midiNotifyCallback, NULL, &gClient);
		MIDIOutputPortCreate(gClient, CFSTR("LaunchpadOut"), &gOutPort);
		MIDIInputPortCreate(gClient, CFSTR("LaunchpadIn"), midiReadProc, NULL, &gInPort);
	}
	pthread_mutex_unlock(&gMidiLock);
	CFRunLoopRun();
}

int isLaunchpadOnlineDarwin(void) {
	CFMutableDictionaryRef matching = IOServiceMatching("IOUSBHostDevice");
	if (matching == NULL) {
		return 0;
	}

	io_iterator_t iter = 0;
	if (IOServiceGetMatchingServices(0, matching, &iter) != KERN_SUCCESS) {
		return 0;
	}

	int found = 0;
	io_service_t service;
	while ((service = IOIteratorNext(iter)) != 0) {
		CFTypeRef vidRef = IORegistryEntryCreateCFProperty(service, CFSTR("idVendor"), kCFAllocatorDefault, 0);
		if (vidRef != NULL) {
			SInt32 vid = 0;
			if (CFGetTypeID(vidRef) == CFNumberGetTypeID()) {
				CFNumberGetValue((CFNumberRef)vidRef, kCFNumberSInt32Type, &vid);
			}
			CFRelease(vidRef);

			if (vid == NOVATION_USB_VENDOR_ID) {
				found = 1;
			}
		}
		IOObjectRelease(service);
		if (found) {
			break;
		}
	}

	IOObjectRelease(iter);
	return found;
}

static int endpointMatchesLaunchpad(MIDIEndpointRef ep, int hwOnline) {
	if (ep == 0) {
		return 0;
	}
	CFStringRef nameRef = NULL;
	if (MIDIObjectGetStringProperty(ep, kMIDIPropertyName, &nameRef) != noErr || nameRef == NULL) {
		return 0;
	}
	char nameBuf[256];
	int matched = 0;
	if (CFStringGetCString(nameRef, nameBuf, sizeof(nameBuf), kCFStringEncodingUTF8)) {
		if (strstr(nameBuf, "MIDI") != NULL || (hwOnline && strcmp(nameBuf, "Port 2") == 0)) {
			matched = 1;
		}
	}
	CFRelease(nameRef);
	return matched;
}

// Opens matching CoreMIDI source & destination endpoints. Returns 1 on success, 0 if not found.
int openLaunchpadEndpoints(MIDIEndpointRef *outDest, MIDIEndpointRef *outSrc) {
	int hwOnline = isLaunchpadOnlineDarwin();
	MIDIEndpointRef foundDest = 0;
	MIDIEndpointRef foundSrc = 0;

	ItemCount numDests = MIDIGetNumberOfDestinations();
	for (ItemCount i = 0; i < numDests; i++) {
		MIDIEndpointRef dest = MIDIGetDestination(i);
		if (endpointMatchesLaunchpad(dest, hwOnline)) {
			foundDest = dest;
			break;
		}
	}

	ItemCount numSrcs = MIDIGetNumberOfSources();
	for (ItemCount i = 0; i < numSrcs; i++) {
		MIDIEndpointRef src = MIDIGetSource(i);
		if (endpointMatchesLaunchpad(src, hwOnline)) {
			foundSrc = src;
			break;
		}
	}

	if (foundDest == 0 || foundSrc == 0) {
		return 0;
	}

	pthread_mutex_lock(&gMidiLock);
	if (gConnectedSource != 0) {
		MIDIPortDisconnectSource(gInPort, gConnectedSource);
		gConnectedSource = 0;
	}
	OSStatus status = MIDIPortConnectSource(gInPort, foundSrc, NULL);
	if (status == noErr) {
		gConnectedSource = foundSrc;
	}
	pthread_mutex_unlock(&gMidiLock);

	if (status != noErr) {
		return 0;
	}

	*outDest = foundDest;
	*outSrc = foundSrc;
	return 1;
}

void closeLaunchpadEndpoints(MIDIEndpointRef src) {
	pthread_mutex_lock(&gMidiLock);
	if (gInPort != 0 && src != 0) {
		MIDIPortDisconnectSource(gInPort, src);
	}
	if (gConnectedSource == src) {
		gConnectedSource = 0;
	}
	pthread_mutex_unlock(&gMidiLock);
}

// Sends a complete SysEx buffer synchronously through gOutPort via MIDISend.
// Returns 0 on success.
int sendCoreMIDISysex(MIDIEndpointRef dest, const unsigned char *data, int length) {
	if (gOutPort == 0 || dest == 0 || data == NULL || length <= 0) {
		return -1;
	}

	// Allocate enough stack/heap space for MIDIPacketList header + SysEx payload.
	size_t bufSize = sizeof(MIDIPacketList) + (size_t)length + 64;
	MIDIPacketList *pktList = (MIDIPacketList *)malloc(bufSize);
	if (pktList == NULL) {
		return -1;
	}

	MIDIPacket *pkt = MIDIPacketListInit(pktList);
	pkt = MIDIPacketListAdd(pktList, bufSize, pkt, 0, (ByteCount)length, data);
	if (pkt == NULL) {
		free(pktList);
		return -1;
	}

	OSStatus status = MIDISend(gOutPort, dest, pktList);
	free(pktList);
	if (status != noErr) {
		return (int)status;
	}

	return 0;
}

