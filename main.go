package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/vishvananda/netlink"
)

func mustRoot() {
	if os.Geteuid() != 0 {
		log.Fatal("this program must be run as root (needs CAP_NET_ADMIN)")
	}
}

func deleteClsact(link netlink.Link) bool {
	qdiscs, err := netlink.QdiscList(link)
	if err != nil {
		log.Printf("failed to list qdiscs on %s: %v", link.Attrs().Name, err)
		return false
	}

	deleted := false
	for _, q := range qdiscs {
		attrs := q.Attrs()
		if attrs == nil {
			continue
		}
		if q.Type() == "clsact" {
			log.Printf("found clsact qdisc on %s, deleting", link.Attrs().Name)
			if err := netlink.QdiscDel(q); err != nil {
				log.Printf("failed to delete clsact on %s: %v", link.Attrs().Name, err)
			} else {
				log.Printf("deleted clsact qdisc on %s", link.Attrs().Name)
				deleted = true
			}
		}
	}

	return deleted
}

func main() {
	iface := flag.String("iface", "eth0", "network interface to clean")
	interval := flag.Duration("interval", 2*time.Second, "polling interval")
	flag.Parse()

	mustRoot()

	link, err := netlink.LinkByName(*iface)
	if err != nil {
		log.Fatalf("failed to get link %q: %v", *iface, err)
	}

	log.Printf("Starting clsact remover on %s (index %d), interval=%s",
		link.Attrs().Name, link.Attrs().Index, interval.String())

	for {
		deleted := deleteClsact(link)
		if !deleted {
			// Optional: uncomment if you want a heartbeat log even when nothing is deleted.
			// log.Printf("no clsact qdisc present on %s", link.Attrs().Name)
		}
		time.Sleep(*interval)
	}
}
