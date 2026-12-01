package deej

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	wca "github.com/moutend/go-wca"
	"go.uber.org/zap"
)

// Per-application output routing through the undocumented IAudioPolicyConfigFactory
// (the same mechanism Windows' "App volume and device preferences" page uses).
// Only the Windows 10 21H2+ / Windows 11 interface variant is implemented.

const (
	audioPolicyConfigClassName = "Windows.Media.Internal.AudioPolicyConfig"

	// vtable slots: IUnknown (0-2) + IInspectable (3-5) + 19 undocumented methods
	vtableSetPersistedDefaultAudioEndpoint = 25

	// device id decoration expected by the policy config for render endpoints
	mmdevapiTokenPrefix = `\\?\SWD#MMDEVAPI#`
	renderInterfaceSufx = `#{e6327cad-dcec-4949-ae8a-991e976a79d2}`

	dataFlowRender       = 0
	roleConsole          = 0
	roleMultimedia       = 1
	routingDeviceStateOK = 1 // DEVICE_STATE_ACTIVE
)

var (
	iidAudioPolicyConfigFactory21H2 = ole.NewGUID("{ab3d4648-e242-459f-b02f-541c70306324}")

	combase                 = syscall.NewLazyDLL("combase.dll")
	procRoGetActivationFact = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString = combase.NewProc("WindowsDeleteString")
)

func newHString(s string) (uintptr, error) {
	utf16, err := syscall.UTF16FromString(s)
	if err != nil {
		return 0, err
	}

	var h uintptr
	hr, _, _ := procWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&utf16[0])),
		uintptr(len(utf16)-1),
		uintptr(unsafe.Pointer(&h)))

	if hr != 0 {
		return 0, fmt.Errorf("WindowsCreateString failed: 0x%x", hr)
	}

	return h, nil
}

// routeProcessesToDevice persistently routes the given processes' render output to the first active render
// device whose friendly name contains targetSubstr (lowercase). returns the pids that were routed successfully.
// all COM work happens on a dedicated, locked OS thread.
func routeProcessesToDevice(logger *zap.SugaredLogger, pids []uint32, targetSubstr string) ([]uint32, error) {
	type result struct {
		routed []uint32
		err    error
	}

	done := make(chan result, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		// E_FALSE (already initialized) is fine here
		_ = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
		defer ole.CoUninitialize()

		routed, err := doRoute(logger, pids, targetSubstr)
		done <- result{routed, err}
	}()

	r := <-done
	return r.routed, r.err
}

func doRoute(logger *zap.SugaredLogger, pids []uint32, targetSubstr string) ([]uint32, error) {
	deviceID, deviceName, err := findRenderDeviceID(targetSubstr)
	if err != nil {
		return nil, fmt.Errorf("find target device: %w", err)
	}

	logger.Debugw("Found routing target device", "name", deviceName, "id", deviceID)

	classID, err := newHString(audioPolicyConfigClassName)
	if err != nil {
		return nil, err
	}
	defer procWindowsDeleteString.Call(classID)

	var factory uintptr
	hr, _, _ := procRoGetActivationFact.Call(
		classID,
		uintptr(unsafe.Pointer(iidAudioPolicyConfigFactory21H2)),
		uintptr(unsafe.Pointer(&factory)))

	if hr != 0 || factory == 0 {
		return nil, fmt.Errorf("get IAudioPolicyConfigFactory (unsupported Windows build?): 0x%x", hr)
	}

	// release the factory when done (IUnknown::Release is vtable slot 2)
	vtable := *(*uintptr)(unsafe.Pointer(factory))
	defer syscall.Syscall(*(*uintptr)(unsafe.Pointer(vtable + 2*unsafe.Sizeof(uintptr(0)))), 1, factory, 0, 0)

	setEndpoint := *(*uintptr)(unsafe.Pointer(vtable + vtableSetPersistedDefaultAudioEndpoint*unsafe.Sizeof(uintptr(0))))

	fullID, err := newHString(mmdevapiTokenPrefix + deviceID + renderInterfaceSufx)
	if err != nil {
		return nil, err
	}
	defer procWindowsDeleteString.Call(fullID)

	routed := []uint32{}

	for _, pid := range pids {
		ok := true

		for _, role := range []uintptr{roleConsole, roleMultimedia} {
			hr, _, _ := syscall.Syscall6(setEndpoint, 5, factory, uintptr(pid), dataFlowRender, role, fullID, 0)
			if hr != 0 {
				logger.Warnw("SetPersistedDefaultAudioEndpoint failed", "pid", pid, "role", role, "hresult", fmt.Sprintf("0x%x", hr))
				ok = false
			}
		}

		if ok {
			routed = append(routed, pid)
		}
	}

	return routed, nil
}

// returns the id and friendly name of the first active render device whose friendly name contains substr
func findRenderDeviceID(substr string) (string, string, error) {
	var enumerator *wca.IMMDeviceEnumerator

	if err := wca.CoCreateInstance(
		wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_ALL, wca.IID_IMMDeviceEnumerator, &enumerator); err != nil {
		return "", "", fmt.Errorf("create device enumerator: %w", err)
	}
	defer enumerator.Release()

	var collection *wca.IMMDeviceCollection
	if err := enumerator.EnumAudioEndpoints(wca.ERender, routingDeviceStateOK, &collection); err != nil {
		return "", "", fmt.Errorf("enumerate render endpoints: %w", err)
	}
	defer collection.Release()

	var count uint32
	if err := collection.GetCount(&count); err != nil {
		return "", "", fmt.Errorf("get device count: %w", err)
	}

	for i := uint32(0); i < count; i++ {
		var device *wca.IMMDevice
		if err := collection.Item(i, &device); err != nil {
			continue
		}

		name, id := deviceNameAndID(device)
		device.Release()

		if name != "" && strings.Contains(strings.ToLower(name), substr) {
			return id, name, nil
		}
	}

	return "", "", errors.New("no active render device matches " + substr)
}

// listRenderDevices returns the friendly names of all active render devices (runs on its own COM thread)
func listRenderDevices() []string {
	done := make(chan []string, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		_ = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
		defer ole.CoUninitialize()

		var names []string

		defer func() {
			_ = recover()
			done <- names
		}()

		var enumerator *wca.IMMDeviceEnumerator
		if err := wca.CoCreateInstance(
			wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_ALL, wca.IID_IMMDeviceEnumerator, &enumerator); err != nil {
			return
		}
		defer enumerator.Release()

		var collection *wca.IMMDeviceCollection
		if err := enumerator.EnumAudioEndpoints(wca.ERender, routingDeviceStateOK, &collection); err != nil {
			return
		}
		defer collection.Release()

		var count uint32
		if err := collection.GetCount(&count); err != nil {
			return
		}

		for i := uint32(0); i < count; i++ {
			var device *wca.IMMDevice
			if err := collection.Item(i, &device); err != nil {
				continue
			}

			if name, _ := deviceNameAndID(device); name != "" {
				names = append(names, name)
			}
			device.Release()
		}
	}()

	return <-done
}

func deviceNameAndID(device *wca.IMMDevice) (name string, id string) {
	var store *wca.IPropertyStore
	if err := device.OpenPropertyStore(wca.STGM_READ, &store); err != nil {
		return "", ""
	}
	defer store.Release()

	value := &wca.PROPVARIANT{}
	if err := store.GetValue(&wca.PKEY_Device_FriendlyName, value); err != nil {
		return "", ""
	}

	id = mmDeviceID(device)
	if id == "" {
		return "", ""
	}

	return value.String(), id
}

// IMMDevice::GetId through the vtable (slot 5); go-wca's own GetId crashes
func mmDeviceID(device *wca.IMMDevice) string {
	vtable := *(*uintptr)(unsafe.Pointer(device))
	getID := *(*uintptr)(unsafe.Pointer(vtable + 5*unsafe.Sizeof(uintptr(0))))

	var idPtr *uint16
	hr, _, _ := syscall.Syscall(getID, 2, uintptr(unsafe.Pointer(device)), uintptr(unsafe.Pointer(&idPtr)), 0)
	if hr != 0 || idPtr == nil {
		return ""
	}
	defer ole.CoTaskMemFree(uintptr(unsafe.Pointer(idPtr)))

	return ole.LpOleStrToString(idPtr)
}
