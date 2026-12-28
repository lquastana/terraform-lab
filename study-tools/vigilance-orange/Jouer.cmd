@echo off
rem Ouvre le jeu : demarre son serveur dans WSL, puis sa fenetre dans Edge ou Chrome.
title Vigilance orange
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0outils\lancer.ps1" %*
if errorlevel 1 pause
