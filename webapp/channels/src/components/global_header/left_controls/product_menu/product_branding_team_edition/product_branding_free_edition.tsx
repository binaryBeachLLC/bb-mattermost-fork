// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
//
// binarybeachio: in-app top-left product branding. Upstream renders the
// Mattermost wordmark + a "TEAM EDITION" / "ENTRY EDITION" badge from license
// state. We render bb-logo + SiteName instead. The "edition" concept is
// upstream-internal and means nothing to a binarybeachio user.
//
// No config option exists for this in TE — source patch is the only way.

import React from 'react';
import {useSelector} from 'react-redux';
import styled from 'styled-components';

import {getConfig} from 'mattermost-redux/selectors/entities/general';

import bbLogo from 'images/bb-logo.png';

const ProductBrandingFreeEditionContainer = styled.span`
    display: flex;
    align-items: center;
    gap: 8px;
`;

const BrandWordmark = styled.span`
    color: rgba(var(--sidebar-text-rgb), 0.95);
    font-family: 'Open Sans', sans-serif;
    font-size: 16px;
    font-weight: 600;
    letter-spacing: 0.01em;
`;

const ProductBrandingFreeEdition = (): JSX.Element => {
    const {SiteName} = useSelector(getConfig);
    const displayName = SiteName || 'BinaryBeach.io Chat';

    return (
        <ProductBrandingFreeEditionContainer tabIndex={-1}>
            <img
                src={bbLogo}
                alt=''
                width={24}
                height={24}
                style={{objectFit: 'contain', borderRadius: '4px'}}
            />
            <BrandWordmark>{displayName}</BrandWordmark>
        </ProductBrandingFreeEditionContainer>
    );
};

export default ProductBrandingFreeEdition;
