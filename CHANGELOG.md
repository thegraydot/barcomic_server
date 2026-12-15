# Changelog

## 1.1.0 - 2026-04-29

### Added

- Add macOS and ARM release builds
- Add Wayland support
- Add long flag names, and the version and completion commands

### Changed

- Type barcodes with the system's own tools, which needs xdotool or ydotool on Linux
- Make the HTTPS certificate valid for a year instead of a day

### Fixed

- Reject a request whose body holds more than the barcode

## 1.0.9 - 2025-10-31

### Updated

- Update dependencies

## 1.0.8 - 2025-09-30

### Updated

- Build with Go 1.24, update dependencies

## 1.0.7 - 2023-11-08

### Fixed

- Listen on every address when the address prompt is left empty

### Updated

- Update dependencies

## 1.0.6 - 2023-10-19

### Added

- Add a Dockerfile

### Updated

- Build with Go 1.21, update dependencies

## 1.0.5 - 2023-09-09

### Added

- Add back the licence file

### Updated

- Update dependencies

## 1.0.4 - 2023-05-10

### Changed

- Serve HTTP by default, with HTTPS behind the k flag
- Move turning off keystrokes from the k flag to the s flag

## 1.0.3 - 2023-03-19

### Fixed

- Fix the address prompt never appearing

## 1.0.2 - 2023-02-25

### Updated

- Update dependencies

## 1.0.1 - 2023-01-22

### Fixed

- Skip the address prompt when an address is given

### Updated

- Update dependencies

## 1.0.0 - 2023-01-14

### Added

- Initial release
