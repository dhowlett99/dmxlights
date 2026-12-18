//go:build darwin

#include <AudioToolbox/AudioToolbox.h>
#include <CoreAudio/CoreAudio.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>
//go:build darwin

#include <AudioToolbox/AudioToolbox.h>
#include <CoreAudio/CoreAudio.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>

#ifndef __INTELLISENSE__
#include "_cgo_export.h"
#else
#include <stddef.h>
#include <stdint.h>
typedef uintptr_t GoUintptr;
typedef ptrdiff_t GoInt;
extern void goAudioInputCallback(GoUintptr handle, float *samples, GoInt count);
#endif

static void audioQueueInputCallback(
    void *inUserData,
    AudioQueueRef inAQ,
    AudioQueueBufferRef inBuffer,
    const AudioTimeStamp *inStartTime,
    UInt32 inNumberPacketDescriptions,
    const AudioStreamPacketDescription *inPacketDescs) {

    if (inBuffer->mAudioDataByteSize > 0) {
        int count = (int)(inBuffer->mAudioDataByteSize / sizeof(float));
        goAudioInputCallback((GoUintptr)inUserData, (float *)inBuffer->mAudioData, (GoInt)count);
    }

    AudioQueueEnqueueBuffer(inAQ, inBuffer, 0, NULL);
}

AudioQueueRef createCoreAudioInputQueue(
    double sampleRate,
    UInt32 framesPerBuffer,
    const char *deviceUID,
    uintptr_t handle,
    OSStatus *outStatus) {

    AudioStreamBasicDescription fmt;
    memset(&fmt, 0, sizeof(fmt));
    fmt.mSampleRate = sampleRate;
    fmt.mFormatID = kAudioFormatLinearPCM;
    fmt.mFormatFlags = kAudioFormatFlagIsFloat | kAudioFormatFlagIsPacked;
    fmt.mBytesPerPacket = sizeof(float);
    fmt.mFramesPerPacket = 1;
    fmt.mBytesPerFrame = sizeof(float);
    fmt.mChannelsPerFrame = 1;
    fmt.mBitsPerChannel = 32;

    AudioQueueRef queue = NULL;
    OSStatus status = AudioQueueNewInput(
        &fmt,
        audioQueueInputCallback,
        (void *)handle,
        NULL,
        kCFRunLoopCommonModes,
        0,
        &queue
    );
    if (status != noErr) {
        *outStatus = status;
        return NULL;
    }

    if (deviceUID != NULL && strlen(deviceUID) > 0) {
        CFStringRef uidRef = CFStringCreateWithCString(kCFAllocatorDefault, deviceUID, kCFStringEncodingUTF8);
        if (uidRef != NULL) {
            AudioQueueSetProperty(queue, kAudioQueueProperty_CurrentDevice, &uidRef, sizeof(uidRef));
            CFRelease(uidRef);
        }
    }

    UInt32 bufferByteSize = framesPerBuffer * sizeof(float);
    for (int i = 0; i < 3; i++) {
        AudioQueueBufferRef buf = NULL;
        status = AudioQueueAllocateBuffer(queue, bufferByteSize, &buf);
        if (status != noErr) {
            AudioQueueDispose(queue, true);
            *outStatus = status;
            return NULL;
        }
        AudioQueueEnqueueBuffer(queue, buf, 0, NULL);
    }

    *outStatus = noErr;
    return queue;
}

OSStatus startCoreAudioQueue(AudioQueueRef queue) {
    if (queue == NULL) return -1;
    return AudioQueueStart(queue, NULL);
}

void stopAndDisposeCoreAudioQueue(AudioQueueRef queue) {
    if (queue == NULL) return;
    AudioQueueStop(queue, true);
    AudioQueueDispose(queue, true);
}

char *listCoreAudioInputDevices(void) {
    AudioObjectPropertyAddress prop = {
        kAudioHardwarePropertyDevices,
        kAudioObjectPropertyScopeGlobal,
        kAudioObjectPropertyElementMain
    };

    UInt32 dataSize = 0;
    if (AudioObjectGetPropertyDataSize(kAudioObjectSystemObject, &prop, 0, NULL, &dataSize) != noErr || dataSize == 0) {
        return NULL;
    }

    int deviceCount = (int)(dataSize / sizeof(AudioDeviceID));
    AudioDeviceID *devices = (AudioDeviceID *)malloc(dataSize);
    if (devices == NULL) {
        return NULL;
    }

    if (AudioObjectGetPropertyData(kAudioObjectSystemObject, &prop, 0, NULL, &dataSize, devices) != noErr) {
        free(devices);
        return NULL;
    }

    size_t cap = 4096;
    size_t len = 0;
    char *result = (char *)malloc(cap);
    if (result == NULL) {
        free(devices);
        return NULL;
    }
    result[0] = '\0';

    for (int i = 0; i < deviceCount; i++) {
        AudioObjectPropertyAddress streamProp = {
            kAudioDevicePropertyStreams,
            kAudioObjectPropertyScopeInput,
            kAudioObjectPropertyElementMain
        };
        UInt32 streamSize = 0;
        if (AudioObjectGetPropertyDataSize(devices[i], &streamProp, 0, NULL, &streamSize) != noErr || streamSize == 0) {
            continue;
        }

        CFStringRef nameRef = NULL;
        UInt32 strSize = sizeof(CFStringRef);
        AudioObjectPropertyAddress nameProp = {
            kAudioObjectPropertyName,
            kAudioObjectPropertyScopeGlobal,
            kAudioObjectPropertyElementMain
        };
        if (AudioObjectGetPropertyData(devices[i], &nameProp, 0, NULL, &strSize, &nameRef) != noErr || nameRef == NULL) {
            continue;
        }

        CFStringRef uidRef = NULL;
        AudioObjectPropertyAddress uidProp = {
            kAudioDevicePropertyDeviceUID,
            kAudioObjectPropertyScopeGlobal,
            kAudioObjectPropertyElementMain
        };
        if (AudioObjectGetPropertyData(devices[i], &uidProp, 0, NULL, &strSize, &uidRef) != noErr || uidRef == NULL) {
            CFRelease(nameRef);
            continue;
        }

        char nameBuf[256];
        char uidBuf[256];
        if (CFStringGetCString(nameRef, nameBuf, sizeof(nameBuf), kCFStringEncodingUTF8) &&
            CFStringGetCString(uidRef, uidBuf, sizeof(uidBuf), kCFStringEncodingUTF8)) {
            size_t needed = strlen(nameBuf) + strlen(uidBuf) + 4;
            if (len + needed >= cap) {
                cap *= 2;
                char *grown = (char *)realloc(result, cap);
                if (grown != NULL) {
                    result = grown;
                }
            }
            if (len + needed < cap) {
                len += (size_t)snprintf(result + len, cap - len, "%s\t%s\n", nameBuf, uidBuf);
            }
        }

        CFRelease(nameRef);
        CFRelease(uidRef);
    }

    free(devices);
    return result;
}
