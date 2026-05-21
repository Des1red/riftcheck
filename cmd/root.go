package cmd

func Run() {
	setupFlagsAndParse()
	checkEarlyExitFlags()
	validateFlags()

	verifyInstall()
	execute()
}
