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

    # Read "DEADBEEF" testing
    with os_open('/dev/mem', os.O_RDONLY) as f:
        """
        https://docs.python.org/3/library/mmap.html
        
        mmap.mmap(
            fileno, 
            length (Byte), 
            flags=MAP_SHARED, 
            prot=PROT_WRITE|PROT_READ, 
            access=ACCESS_DEFAULT[, offset])
        """
        with mmap.mmap(f, device_bar_size, flags=mmap.MAP_SHARED, prot=mmap.PROT_READ, offset=device_bar_addr) as m:
            UNIT_LENGTH = 4
            iteration = int(32 / UNIT_LENGTH)

            print(f"Reading from BAR 0:")
            m.seek(0)

            for i in range(iteration):
                print(m.read(UNIT_LENGTH).hex())
    
    
    

