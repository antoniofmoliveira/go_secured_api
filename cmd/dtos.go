package main

type Login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}

// key is the username
var users = map[string]Login{}
