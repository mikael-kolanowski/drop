package service

import (
	"net"
	"net/url"
	"os"
	"strconv"

	"github.com/hashicorp/mdns"
)

const serviceDNSName = "_drop._tcp"

type Peer struct {
	*mdns.ServiceEntry
}

func (p *Peer) URL() string {
	host := p.AddrV4.String()
	if p.AddrV4 == nil {
		host = p.AddrV6IPAddr.String()
	}
	u := url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(p.Port))}
	return u.String()
}

func Advertise(port int) (*mdns.Server, error) {
	host, err := os.Hostname()
	if err != nil {
		return nil, err
	}

	info := []string{"PeerId goes here", "version info goes here"}
	iface, ips := discoveryNetwork()
	entry, err := mdns.NewMDNSService(host, serviceDNSName, "", "", port, ips, info)
	if err != nil {
		return nil, err
	}

	return mdns.NewServer(&mdns.Config{Zone: entry, Iface: iface})
}

func Discover(onPeer func(*Peer)) error {
	entries := make(chan *mdns.ServiceEntry, 4)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for entry := range entries {
			onPeer(&Peer{entry})
		}
	}()

	params := mdns.DefaultParams(serviceDNSName)
	params.Interface, _ = discoveryNetwork()
	params.Entries = entries
	err := mdns.Query(params)
	close(entries)
	<-done
	return err
}

// discoveryNetwork scopes IPv6 multicast and advertises the IPv4 mDNS source
// address because the hostname may resolve to loopback.
func discoveryNetwork() (*net.Interface, []net.IP) {
	// DialUDP selects a source address without sending a packet.
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353})
	if err != nil {
		return nil, nil // Fall back to the mDNS defaults without an IPv4 route.
	}
	defer conn.Close()
	localIP := conn.LocalAddr().(*net.UDPAddr).IP
	return interfaceForIP(localIP), []net.IP{localIP}
}

func interfaceForIP(localIP net.IP) *net.Interface {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if network, ok := addr.(*net.IPNet); ok && network.IP.Equal(localIP) {
				return &iface
			}
		}
	}
	return nil
}
