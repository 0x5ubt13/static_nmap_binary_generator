# Static Nmap Binary Generator

Generate a static Nmap binary for your target bastion host's architecture in just one interactive command

## Tool drop featured in blog post

Chances are you came here from the PTP blog post. If you didn't, check it out [here](https://www.pentestpartners.com/security-blog/compiling-static-Nmap-binary-for-jobs-in-restricted-environments)!

## Prerequisites and usage

This tool uses Go and Docker. If you're unfamiliar with Go, aside from encouraging you to give it a go (pun intended), you'll only need to install it, clone the repo, and run the following: `go run main.go`. Make sure the Docker engine (or equivalent), is running and you have access to it! Otherwise the program will simply exit.   

## Why

Nmap's official binaries are dynamically linked. That means you won't likely be able to run it if you drop it into a restricted environment you want to enumerate from. Scouring the internet for static binaries, be it Nmap or any other type, might constitute a very dangerous exercise and a huge blunder, as you're about to use a black box you have no control over, or any guarantee it will contain what you want. The only way for you to be absolutely sure those binaries do not contain unwanted functions is to reverse engineer the hell out of them, and you would be tempted to risk running it instead of spending the time making sure it's safe first.

## Solution

Creating your own static Nmap binary! This way you know exactly what's going into that file, instad of risking a nasty surprise. All the code contained in this repo is open-source, so you can see exactly what's happening behind the scenes. You can even copy/paste the command from [line 17 of main.go](https://github.com/0x5ubt13/static_nmap_binary_generator/blob/7d2e943412287c91be076ffb014d37eafe66cb31/main.go#L17), subtitute the variables yourself manually, and run it in your terminal. Alternatively, you can grab the sample from the PTP blog post :)


