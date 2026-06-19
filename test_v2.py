def greet(name, greeting="Hello"):
    message = greeting + ", " + name + "!"
    print(message)
    return message

def multiply(a, b):
    return a * b

def main():
    result = multiply(3, 4)
    greet("World", "Hi")
    print("Result:", result)
    print("Done")
