package main

import "os/exec"

func prepare(*exec.Cmd, string)    {}
func afterStart(*exec.Cmd, string) {}

func launchDenied(error) bool { return false }
