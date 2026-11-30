### Topics:

- Why go?
- Varaible declarations
- Data Types.
- interperted Vs Compiled

### Why go?

- go is a staticly typed language, which give us more control over the types,
  it also has a type inferance, so no need to explicitly define the data type.

### Varaible declarations

- We can use something such as var variablename dataType = someValue
  or directly variableName := value, and the type inferance will do the rest.

### Data Types:

- go has default data types such as: int, string, float64, complex128, bool, uint
  but it also has custom ones such as int16, int32..explicitly

- if you do not have a sepcific performance concern so please use the default.

### interperted Vs Compiled

One of the most convenient things about using a compiled language like Go for Textio is that when we deploy our server we don't need to include any runtime language dependencies like Node or a Python interpreter. We just add the pre-compiled binary to the server and start it up!

we have 3 categories:
1- interperted: Python, ruby
2- Compiled via VM: Java, C#
3- Directly translated to machine code: c, rust, zig, go

The prons of compiled over interperted is that the speed, and we just need the excuitive application on the production,
also the user does not have to install the interpreter to use the program, and no need to ship the source code to the user.

While go is translated directly it's not as fast as c, rust and zig..
maybe it's in the category of Java, and C# 'it's faster'
and this is beacaure go runtime, which handles the concurrancy, goroutines, threadsds, and btw the garbage collector.

It's faster than java because it does not require Complete virtual machine to be compiled.

**See me later**
