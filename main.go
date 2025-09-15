package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/rivo/tview"
)

func runCommand(form tview.Form) {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	command := fmt.Sprintf(`
		docker run --rm --platform=%v/%v -v "%s":/out -w /tmp ubuntu:22.04 bash -lc '
	  	set -euo pipefail
	  	export DEBIAN_FRONTEND=noninteractive
	  	apt-get update && apt-get install -y --no-install-recommends \
	  	  build-essential ca-certificates curl bzip2 xz-utils pkg-config perl python3 file git \
	  	  automake autoconf libtool m4 zlib1g-dev

	  	# Build OpenSSL (static)
	  	OSSL=%v
	  	curl -fsSLO "https://www.openssl.org/source/openssl-$OSSL.tar.gz"
	  	tar xzf "openssl-$OSSL.tar.gz" && cd "openssl-$OSSL"
	  	./Configure no-shared no-zlib linux-x86_64 -static --prefix=/opt/ossl
	  	make -j"$(nproc)" && make install_sw
	  	cd /tmp

	  	# Build PCRE2 (static)
	  	PCRE2=%v
	  	curl -fsSLO "https://github.com/PCRE2Project/pcre2/releases/download/pcre2-$PCRE2/pcre2-$PCRE2.tar.bz2"
	  	tar xjf "pcre2-$PCRE2.tar.bz2" && cd "pcre2-$PCRE2"
	  	./configure --disable-shared --enable-static --prefix=/opt/pcre2
	  	make -j"$(nproc)" && make install
	  	cd /tmp

	  	# Build Nmap
	  	NMAP=%v
	  	curl -fsSLO "https://nmap.org/dist/nmap-$NMAP.tar.bz2"
	  	tar xjf "nmap-$NMAP.tar.bz2" && cd "nmap-$NMAP"
	  	export CPPFLAGS="-I/opt/ossl/include -I/opt/pcre2/include"
	  	export LDFLAGS="-L/opt/ossl/lib -L/opt/pcre2/lib -static -static-libstdc++ -static-libgcc"
	  	export LIBS="-lpcre2-8 -ldl -lpthread -lz"
	  	./configure \
	  	  --with-openssl=/opt/ossl \
	  	  --with-libpcre=/opt/pcre2 \
	  	  --with-libpcap=included \
	  	  --with-libdnet=included \
	  	  --without-zenmap --without-ndiff --without-nmap-update
	  	sed -i -e "s/^shared: /shared: #/" libpcap/Makefile || true
	  	make -j1 V=1 nmap
	  	strip nmap

	  	# Bundle binary + all NSE data
	  	mkdir -p /out/nmap-bundle/nmap-data
	  	cp nmap /out/nmap-bundle/nmap-linux-amd64-static
	  	cp -r scripts nselib /out/nmap-bundle/nmap-data/
	  	cp nse_main.lua nmap-services nmap-protocols nmap-service-probes \
	  	   nmap-mac-prefixes nmap-os-db nmap-payloads nmap-rpc \
	  	   /out/nmap-bundle/nmap-data/ 2>/dev/null || true

	  	tar -C /out -czf /out/nmap-linux-amd64-static-bundle.tar.gz nmap-bundle

	  	# Show results
	  	echo "===== OUTPUT ====="; ls -lah /out; echo "===== FILE TYPE ====="
	  	file /out/nmap-bundle/nmap-linux-amd64-static || true
		'
	`, func() string {
		_, option := form.GetFormItemByLabel("Target OS").(*tview.DropDown).GetCurrentOption()
		return option
	}(),
		form.GetFormItemByLabel("Target architecture").(*tview.InputField).GetText(),
		dir,
		form.GetFormItemByLabel("OpenSSL Version").(*tview.InputField).GetText(),
		form.GetFormItemByLabel("PCRE2 Version").(*tview.InputField).GetText(),
		form.GetFormItemByLabel("Nmap Version").(*tview.InputField).GetText(),
	)

	fmt.Println("Running command...")
	fmt.Println(command)

	cmd := exec.Command("bash", "-c", command)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func getFlags() *tview.Form {
	// Defining confirmation modal
	break_confirmation := false
	var form *tview.Form

	// Loop until user confirms
	for {
		if break_confirmation {
			break
		}

		app := tview.NewApplication()
		form = tview.NewForm().
			AddInputField("Target architecture", "amd64", 20, nil, nil).
			AddDropDown("Target OS", []string{"linux", "windows", "darwin"}, 0, nil).
			AddInputField("Nmap Version", "7.98", 20, nil, nil).
			AddInputField("OpenSSL Version", "1.1.1w", 20, nil, nil).
			AddInputField("PCRE2 Version", "10.43", 20, nil, nil).
			AddButton("Run", func() {
				app.Stop()
			})

		// Run form app
		form.SetBorder(true).SetTitle(" How would you like your new binary? Use [yellow]Tab[white] and [yellow]Arrow Keys[white] to navigate. Then press [yellow]<enter>[white] to confirm ").SetTitleAlign(tview.AlignLeft)
		if err := app.SetRoot(form, true).EnableMouse(true).Run(); err != nil {
			panic(err)
		}

		confirmation_app := tview.NewApplication()
		modal := tview.NewModal().
			SetText("Are you sure all these vars look good?" +
				fmt.Sprintf("\n\nTarget OS: %s\n", func() string {
					_, option := form.GetFormItemByLabel("Target OS").(*tview.DropDown).GetCurrentOption()
					return option
				}()) +
				fmt.Sprintf("Target Architecture: %s\n", form.GetFormItemByLabel("Target architecture").(*tview.InputField).GetText()) +
				fmt.Sprintf("Nmap Version: %s\n", form.GetFormItemByLabel("Nmap Version").(*tview.InputField).GetText()) +
				fmt.Sprintf("OpenSSL Version: %s\n", form.GetFormItemByLabel("OpenSSL Version").(*tview.InputField).GetText()) +
				fmt.Sprintf("PCRE2 Version: %s\n", form.GetFormItemByLabel("PCRE2 Version").(*tview.InputField).GetText())).
			AddButtons([]string{"Yes, run it!", "No, get me back to the form", "Cancel everything and exit"}).
			SetDoneFunc(func(buttonIndex int, buttonLabel string) {
				switch buttonLabel {
				case "Yes, run it!":
					confirmation_app.Stop()
					break_confirmation = true
				case "No, get me back to the form":
					confirmation_app.Stop()
				case "Cancel everything and exit":
					confirmation_app.Stop()
					fmt.Println("Exiting...")
					os.Exit(0)
				}
			})

		// Run confirmation modal
		if err := confirmation_app.SetRoot(modal, false).SetFocus(modal).Run(); err != nil {
			panic(err)
		}
	}

	return form
}

func main() {
	form := getFlags()
	runCommand(*form)
	fmt.Println("Done!")
}
