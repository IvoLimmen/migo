package main

import (
	"testing"
)

func TestMakeChangedFiles(t *testing.T) {
	changes := makeChangedFiles("")

	if len(changes) != 0 {
		t.Error(`makeChangedFiles("") should have been an empty array`)
	}
}

func TestMakeChangedFiles2(t *testing.T) {
	changes := makeChangedFiles(` M xxx
        M /projectX/module1/src/main/java/package/File1.java
        D /projectX/module2/src/main/java/package/File2.java
        M /projectX/module2/src/main/java/package/File3.java
        M /projectX/module2/src/main/java/package/Object.java
        M /projectX/module1/src/main/java/package/Object2.java
				A /projectX/module1/src/main/java/package/Object3.java
				?? /projectX/module3/src/main/java/package/Object4.java
`)

	if len(changes) != 7 {
		t.Error(`makeChangedFiles(xxx) should have returned an array with 7 files`)
	}
}

func TestMakeChangedFiles3(t *testing.T) {
	changes := makeChangedFiles(` M xxx
        M /module1/src/main/java/package/File1.java
        D /module2/src/main/java/package/File2.java
        M ../module2/src/main/java/package/File3.java
        M ../module2/src/main/java/package/Object.java
        M ../module1/src/main/java/package/Object2.java
				A /module1/src/main/java/package/Object3.java
				?? /module3/src/main/java/package/Object4.java
`)

	if len(changes) != 4 {
		t.Error(`makeChangedFiles(xxx) should have returned an array with 4 files`)
	}
}
