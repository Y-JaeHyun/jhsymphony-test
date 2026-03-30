def greet(name: str) -> str:
    return f"Hello, {name}!"

def add(a: int, b: int) -> int:
    return a + b

def cube(n: int) -> int:
    return n ** 3

if __name__ == "__main__":
    print(greet("World"))
    print(add(1, 2))
    print(cube(3))
