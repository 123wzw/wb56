function greet(name) {
    const message = "Hello, " + name;
    console.log(message);
    return message;
}

function add(a, b) {
    return a + b;
}

function main() {
    const result = add(1, 2);
    greet("World");
    console.log(result);
}
