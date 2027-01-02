use encoding_rs::WINDOWS_1252;
use std::fs;
use std::env;
use std::io::self;

fn eval(file : String){
    let lines: Vec<&str> = file.split('.').collect();

    let program_conter:u32 = 0;//don't need to be negative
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
    eval(source);



    Ok(())
}
