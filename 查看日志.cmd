@echo off
chcp 65001 >nul
cd /d "%~dp0"
node scripts\lan.mjs --logs
if errorlevel 1 pause
