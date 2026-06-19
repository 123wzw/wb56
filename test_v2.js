function greet(name, greeting = "Hello") {
    const message = `${greeting}, ${name}!`;
    console.log(message);
    return message;
}

function multiply(a, b) {
    return a * b;
}

function main() {
    const result = multiply(3, 4);
    greet("World", "Hi");
    console.log("Result:", result);
    console.log("Done");
}
