package main

import (
	"github.com/atotto/clipboard"
	"github.com/getlantern/systray"
	"github.com/pkg/browser"

	icon "github.com/jsonic-co/proxyapi/icons"
	"github.com/jsonic-co/proxyapi/inputbox"
	"github.com/jsonic-co/proxyapi/libproxy"
	"github.com/jsonic-co/proxyapi/notifier"
)

var (
	VersionName string
	VersionCode string
)

var (
	mStatus          *systray.MenuItem
	mCopyAccessToken *systray.MenuItem
)

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetIcon(icon.Data)
	systray.SetTooltip("ProxyApi v" + VersionName + " (" + VersionCode + ") - created by NBTX")

	/** Set up menu items. **/

	// Status
	mStatus = systray.AddMenuItem("Starting...", "")
	mStatus.Disable()
	mCopyAccessToken = systray.AddMenuItem("Copy Access Token...", "")
	mCopyAccessToken.Disable()

	systray.AddSeparator()

	// Open Jsonic Interface
	mOpenJsonic := systray.AddMenuItem("Open Jsonic", "")

	systray.AddSeparator()

	// View Help
	mViewHelp := systray.AddMenuItem("Help...", "")
	// Set Proxy Authentication Token
	mSetAccessToken := systray.AddMenuItem("Set Access Token...", "")
	// Check for Updates
	mUpdateCheck := systray.AddMenuItem("Check for Updates...", "")

	systray.AddSeparator()

	// Quit Proxy
	mQuit := systray.AddMenuItem("Quit ProxyApi", "")

	/** Start proxy server. **/
	go runJsonicProxy()

	/** Wait for menu input. **/
	for {
		select {
		case <-mOpenJsonic.ClickedCh:
			_ = browser.OpenURL("https://jsonic.ir/")

		case <-mCopyAccessToken.ClickedCh:
			_ = clipboard.WriteAll(libproxy.GetAccessToken())
			_ = notifier.Notify("ProxyApi", "Proxy Access Token copied...", "The Proxy Access Token has been copied to your clipboard.", notifier.GetIcon())

		case <-mViewHelp.ClickedCh:
			_ = browser.OpenURL("https://github.com/jsonic-co/proxyapi/wiki")

		case <-mSetAccessToken.ClickedCh:
			newAccessToken, success := inputbox.InputBox("ProxyApi", "Please enter the new Proxy Access Token...\n(Leave this blank to disable access checks.)", "")
			if success {
				libproxy.SetAccessToken(newAccessToken)

				if len(newAccessToken) == 0 {
					_ = notifier.Notify("ProxyApi", "Proxy Access check disabled.", "**Anyone can access your proxy server!** The Proxy Access Token check has been disabled.", notifier.GetIcon())
				} else {
					_ = notifier.Notify("ProxyApi", "Proxy Access Token updated...", "The Proxy Access Token has been updated.", notifier.GetIcon())
				}
			}

		case <-mUpdateCheck.ClickedCh:
			// TODO: Add update check.
			_ = browser.OpenURL("https://github.com/jsonic-co/proxyapi")

		case <-mQuit.ClickedCh:
			systray.Quit()
			return
		}
	}
}

func onExit() {
}

func runJsonicProxy() {
	libproxy.Initialize("jsonic", "127.0.0.1:9159", "https://jsonic.ir", "", "", onProxyStateChange, true, nil)
}

func onProxyStateChange(status string, isListening bool) {
	mStatus.SetTitle(status)

	if isListening {
		mCopyAccessToken.Enable()
	}
}
