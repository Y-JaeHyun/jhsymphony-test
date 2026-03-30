from main import greet, add, cube

def test_greet():
    assert greet("Alice") == "Hello, Alice!"

def test_add():
    assert add(1, 2) == 3

def test_cube():
    assert cube(3) == 27
    assert cube(0) == 0
    assert cube(-2) == -8
