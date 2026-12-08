#!/bin/bash
if [ -f "repoan.exe" ]; then
  echo "Error: repoan.exe exists"
  exit 1
fi
touch repoan.exe
if [[ $(git status --porcelain) != *repoan.exe* ]]; then
  echo "Success: repoan.exe is ignored"
  rm repoan.exe
  exit 0
else
  echo "Error: repoan.exe is not ignored"
  rm repoan.exe
  exit 1
fi
