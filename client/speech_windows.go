package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// The text and gender arrive in environment variables, so they are never parsed
// as code. A voice in the language of the default voice is preferred.
const speakScript = "$ErrorActionPreference = 'Stop'; Add-Type -AssemblyName System.Speech; " +
	"$s = New-Object System.Speech.Synthesis.SpeechSynthesizer; " +
	"if ($env:ID_BOGY_VOICE) { " +
	"$culture = $s.Voice.Culture.Name; " +
	"$v = @($s.GetInstalledVoices() | " +
	"Where-Object { $_.Enabled -and $_.VoiceInfo.Gender -eq $env:ID_BOGY_VOICE } | " +
	"Sort-Object { $_.VoiceInfo.Culture.Name -ne $culture }); " +
	"if ($v.Count -eq 0) { [Console]::Error.Write('no ' + $env:ID_BOGY_VOICE + ' voice is installed'); exit 1 }; " +
	"$s.SelectVoice($v[0].VoiceInfo.Name) }; " +
	"$s.Speak($env:ID_BOGY_TEXT)"

// newVoice uses the speech engine included in Windows, through the Windows
// PowerShell that is also included. gender is "male", "female" or "" for the
// default voice.
func newVoice(gender string) (func(context.Context, string) error, error) {
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(powershell); err != nil {
		return nil, fmt.Errorf("-speak needs Windows PowerShell: %w", err)
	}
	return func(ctx context.Context, text string) error {
		cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-Command", speakScript)
		cmd.Env = append(os.Environ(), "ID_BOGY_TEXT="+text, "ID_BOGY_VOICE="+gender)
		const createNoWindow = 0x08000000 // keep it away from our console
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
		return runVoice(cmd)
	}, nil
}
