package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	sendInput        = user32.NewProc("SendInput")
)

const (
	inputKeyboard = 1
	keyExtended   = 0x0001
	keyUp         = 0x0002
	vkLeftWin     = 0x5b
	vkRightWin    = 0x5c
	vkAlt         = 0x12
	vkG           = 0x47
)

type keyboardInput struct {
	virtualKey uint16
	scan       uint16
	flags      uint32
	time       uint32
	extraInfo  uintptr
}

// Win32 INPUT contains a union. Its largest member (MOUSEINPUT) is eight
// bytes larger than KEYBDINPUT on both 32-bit and 64-bit Windows.
type input struct {
	kind uint32
	key  keyboardInput
	_    [8]byte
}

func held(key uintptr) bool {
	state, _, _ := getAsyncKeyState.Call(key)
	return state&0x8000 != 0
}

func send(events []input) (int, error) {
	sent := 0
	for sent < len(events) {
		count, _, err := sendInput.Call(uintptr(len(events)-sent), uintptr(unsafe.Pointer(&events[sent])), unsafe.Sizeof(input{}))
		if count == 0 {
			if err == syscall.Errno(0) {
				return sent, errors.New("Windows did not accept keyboard input")
			}
			return sent, fmt.Errorf("SendInput: %w", err)
		}
		sent += int(count)
	}
	return sent, nil
}

func pressWinAltG() error {
	if held(vkG) {
		return errors.New("G is already held down")
	}
	var presses []input
	if !held(vkLeftWin) && !held(vkRightWin) {
		presses = append(presses, input{kind: inputKeyboard, key: keyboardInput{virtualKey: vkLeftWin, flags: keyExtended}})
	}
	if !held(vkAlt) {
		presses = append(presses, input{kind: inputKeyboard, key: keyboardInput{virtualKey: vkAlt}})
	}
	presses = append(presses, input{kind: inputKeyboard, key: keyboardInput{virtualKey: vkG}})

	sent, pressErr := send(presses)
	var releases []input
	for i := sent - 1; i >= 0; i-- {
		event := presses[i]
		event.key.flags |= keyUp
		releases = append(releases, event)
	}
	_, releaseErr := send(releases)
	return errors.Join(pressErr, releaseErr)
}

func main() {
	if err := pressWinAltG(); err != nil {
		fmt.Fprintln(os.Stderr, "clipsave:", err)
		os.Exit(1)
	}
}
