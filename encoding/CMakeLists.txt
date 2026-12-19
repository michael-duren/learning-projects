cmake_minimum_required(VERSION 3.10)
project(encoding VERSION 1.0 LANGUAGES C)

set(CMAKE_C_STANDARD 11)
set(CMAKE_C_STANDARD_REQUIRED ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

include_directories(include)

add_library(base64 STATIC
    src/base64.c
)

target_compile_options(base64 PRIVATE
    -Wall
    -Wextra
    -Wpedantic
)

add_executable(encoding
    src/main.c
)

target_link_libraries(encoding PRIVATE base64)

target_compile_options(encoding PRIVATE
    -Wall
    -Wextra
    -Wpedantic
)

# Optional: Enable testing
enable_testing()
add_subdirectory(tests)
