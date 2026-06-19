def greet(name):
    message = "Hello, " + name
    print(message)
    return message

def add(a, b):
    return a + b

def main():
    result = add(1, 2)
    greet("World")
    print(result)
