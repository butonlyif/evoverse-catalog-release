import os, sys, contextlib
import pypci
import mmap

VENDOR_ID = 0x1f7a
DEVICE_ID = 0x0100

@contextlib.contextmanager
def os_open(*args, **kwargs):
    fd = os.open(*args, **kwargs)
    try:
        yield fd
    finally:
        os.close(fd)

if __name__ == "__main__":
    device = pypci.lspci(vendor = VENDOR_ID, device = DEVICE_ID)
    print(f"Target Device's Bar: {device[0].bar}")

    device_bar_addr = device[0].bar[0].addr
    device_bar_size = device[0].bar[0].size
    print(f"Target Device's Bar 0 addr: {hex(device_bar_addr)}")
    print(f"Target Device's Bar 0 size: {hex(device_bar_size)}")
    
    INPUT_STRING = "1234567890abcdef"

    IS_ASCII_BIN = INPUT_STRING.encode(encoding="ascii")
    with os_open('/dev/mem', os.O_RDWR | os.O_SYNC) as f:
        """
        https://docs.python.org/3/library/mmap.html
        
        mmap.mmap(
            fileno, 
            length (Byte), 
            flags=MAP_SHARED, 
            prot=PROT_WRITE|PROT_READ, 
            access=ACCESS_DEFAULT[, offset])
        """
        with mmap.mmap(f, device_bar_size, flags=mmap.MAP_SHARED, prot=mmap.PROT_WRITE|mmap.PROT_READ, offset=device_bar_addr) as m:
            m.seek(0)
            print(f"Writing to BAR 0: {IS_ASCII_BIN.hex()}")
            wrt_len = m.write(IS_ASCII_BIN)
            print(wrt_len)

            m.seek(0)
            print(m.read(8).hex())

