package main

import "fmt"

func main() {
	if err := validateAtGateway("session-verified"); err != nil {
		fmt.Println("checkout rejected:", err)
		return
	}
	fmt.Println("checkout request accepted")
}

func validateAtGateway(session string) error {
	if session != "session-verified" {
		return fmt.Errorf("invalid session")
	}
	return nil
}
