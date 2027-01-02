use encoding_rs::WINDOWS_1252;
use std::collections::hash_map;
use std::fs;
use std::env;
use std::io::self;
use std::collections::HashMap;

struct Type{
    keyword : String,
    baseValue : i32,
}
struct Variable{
    Type : Type,
    value : i32,
}

struct Function{
    line : usize,
    args : HashMap<String,Variable>
}
struct Interpreter {
    variables: HashMap<String, HashMap<Vec<String>, Variable>>,
    functions: HashMap<String, Function>,
    code_stack: Vec<(String, usize)>,
    type_list: Vec<Type>,
    program_linked : String,
}
impl Interpreter {

    fn eval(&mut self){
        let source = self.program_linked.clone();

        let mut lines: Vec<&str> = source.split('.').collect();
        lines.retain(|x| x != &"");
        let mut program_counter:usize = 0;

        while program_counter < lines.len(){
            let line:&str = lines[program_counter];
            program_counter = self.eval_line(line,program_counter,&lines);


        }
    }


    fn eval_line(&mut self,given_line:&str,program_counter: usize,program: &[&str]) -> usize{
        let mut line = given_line.trim_start().to_string();
        line = line.replace(":", " :");

        let line_split: Vec<&str> = line.split_whitespace().collect();
        let Some(used_keyword) = line_split.first() else {
            return program_counter + 1;
        };
        match *used_keyword {
            "TEST" => print!("{}",line_split[1]), // test instruction
            _ => {}
        }

        program_counter + 1
    }
}




fn main() -> io::Result<()> {

    let args : Vec<String> = env::args().collect();

    //read a file with the cp1252 encoding
    let bytes = fs::read(&args[1])?;

    let (source, _, had_errors) = WINDOWS_1252.decode(&bytes); // decode the file

    if had_errors {
        return Err(std::io::Error::new(
            std::io::ErrorKind::InvalidData,
            "Le fichier contient des octets invalides pour Windows-1252",
        ));
    }
    let source = source.into_owned();
    let mut interpreter = Interpreter {
        variables: HashMap::new(),
        functions: HashMap::new(),
        code_stack: Vec::new(),
        type_list: Vec::new(),
        program_linked: source,
    };
    interpreter.eval();


    Ok(())
}
