package singletonpattern

import (
	"fmt"
	"sync"
)

var lock = &sync.Mutex{}

type single struct {
	
}

var singleInstance *single

func GetInstance() *single {
	
	// for mutliple goroutines this two conditions are needed 
	// first condition if it is nil 
	// multiple goroutines will go inside
	if singleInstance == nil {
		lock.Lock()

		defer lock.Unlock()

		// only one goroutine can go inside
		// since first goroutine goes inside and create a single instance
		// second gorotuines or other goroutines go inside if it is only nil but since first goroutine
		// are already created it goes to else condition
		if singleInstance == nil {
			
			fmt.Println("Creating single instance now.")
			singleInstance = &single{}
		} else {
			fmt.Println("Single instance already created.")
		}
	} else {
		fmt.Println("Single instance already created1.")
	}
	return singleInstance

}
//🔹 Why use Singleton

// 1️⃣ What is Singleton?

// Singleton is a creational design pattern that ensures a class has only one instance and provides a global access point to that instance.

// In simple words:
// 👉 No matter how many times you ask, you always get the same object.

// 2️⃣ Why do we need Singleton?

// Because some resources must be shared and controlled, not duplicated.

// 🔹 Real-world problems Singleton solves

// Multiple DB connections created accidentally

// Multiple loggers writing to same file

// Multiple config objects with different values

// Singleton prevents inconsistency and waste of resources.