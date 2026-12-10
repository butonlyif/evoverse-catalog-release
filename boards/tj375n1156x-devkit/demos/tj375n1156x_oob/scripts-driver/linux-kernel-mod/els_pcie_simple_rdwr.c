#include <linux/module.h>
#include <linux/init.h>
#include <linux/pci.h>

/* Meta Information */
MODULE_LICENSE("GPL");
MODULE_AUTHOR("Elitestek Ltd.");
MODULE_DESCRIPTION("A simple LKM for a PCIe read request");

#define VENDOR_ID 0x1f7a
#define DEVICE_ID 0x0100

// PCIe device
static struct pci_dev *ptr;

// ptr to PCI device's Bar0
static void __iomem *parport_bar0;

static void read_mem_and_print(void) {
	u32 regval;

	// https://www.makelinux.net/ldd3/chp-9-sect-4.shtml
	// read in the 32 byte from the address
	regval = ioread32((parport_bar0));
	printk("els_pcie - read_mem_and_print: %x\n", regval);
}

static void write_mem_and_print(void) {
	u32 wr_msg = 0x90abcdef;

	// https://www.makelinux.net/ldd3/chp-9-sect-4.shtml
	iowrite32(wr_msg, (parport_bar0));
	printk("els_pcie - write_mem_and_print: %x\n", wr_msg);
}

/**
 * @brief This function is called, when the module is loaded into the kernel
 */
static int __init my_init(void) {
	printk("Elitestek PCIe kernel init\n");

	// Requesting the device
	u16 val;
	ptr = pci_get_device(VENDOR_ID, DEVICE_ID, ptr);
	if (ptr == NULL) {
		printk("els_pcie Cannot see PCI device as requested!\n");
		return -1;
	}

	if (pci_enable_device(ptr) < 0) {
		printk("els_pcie Cannot enable pcie device!\n");
		return -1;
	}

	pci_read_config_word(ptr, PCI_VENDOR_ID, &val);
	printk("els_pcie - VENDOR_ID: 0x%x\n", val);

	pci_read_config_word(ptr, PCI_DEVICE_ID, &val);
	printk("els_pcie - DEVICE_ID: 0x%x\n", val);

	// Request and map bar0 address to CPU address
	if (pci_request_region(ptr, 0, "els_pcie")) {
		printk("els_pcie - Could not request bar0! maybe already in use?\n");
		return -1;
	}

	parport_bar0 = pci_iomap(ptr, 0, pci_resource_len(ptr, 0));

	read_mem_and_print();
	write_mem_and_print();

	return 0;
}

/**
 * @brief This function is called, when the module is removed from the kernel
 */
static void __exit my_exit(void) {
	printk("els_pcie - exit\n");
	pci_release_region(ptr, 0);
}

module_init(my_init);
module_exit(my_exit);


