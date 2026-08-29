
import argparse
from argparse import ArgumentParser
from pathlib import Path

from proto_schema_parser.ast import File, Option
from proto_schema_parser.generator import Generator
from proto_schema_parser.parser import Parser

GO_PKG_OPT = "go_package"


def ensure_go_package(ast: File, package: str) -> bool:
    # option go_package = "github.com/pretty-weed/poyekhali/pkg/krpcpb";
    insert_idx = len(ast.file_elements)
    for idx, fe in enumerate(ast.file_elements):
        if isinstance(fe, Option):
            insert_idx = min(insert_idx, idx)
                
            if fe.name == GO_PKG_OPT:
                if fe.value == package:
                    return False
                fe.value = package
                return True    
    # Did not find option, insert it
    ast.file_elements.insert(insert_idx, Option(GO_PKG_OPT, package))
    return True


def main() -> None:
    parser: ArgumentParser = argparse.ArgumentParser()
    parser.add_argument("filepath", type=Path)
    parser.add_argument("gen_package", type=str)
    parser.add_argument("--out_file")
    #parser.add_argument("out_dir", type=Path)

    parsed = parser.parse_args()
    if parsed.out_file is None:
        parsed.out_file = parsed.filepath
    else:
        parsed.out_file = Path(parsed.out_file)

    proto: File = Parser().parse(parsed.filepath.read_text())
    changed = ensure_go_package(proto, parsed.gen_package)
    if changed:
        generated: str = Generator().generate(proto)
        generated = generated.replace(
            'option optimize_for = "Identifier(name=\'LITE_RUNTIME\')";',
            'option optimize_for = LITE_RUNTIME;'
        )
        parsed.out_file.write_text(generated)